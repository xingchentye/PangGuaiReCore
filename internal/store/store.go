// Package store 基于纯 Go 的 modernc.org/sqlite 实现本地持久化。
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	_ "modernc.org/sqlite"

	"github.com/xingchentye/PangGuaiReCore/internal/errs"
	"github.com/xingchentye/PangGuaiReCore/internal/model"
)

// defaultOpTimeout 单次数据库操作默认超时。
const defaultOpTimeout = 5 * time.Second

// Store 是本地 SQLite 存储句柄。
type Store struct {
	db        *sql.DB
	opTimeout time.Duration

	stmtSaveSession      *sql.Stmt
	stmtGetSession       *sql.Stmt
	stmtGetLatestSession *sql.Stmt
	stmtClearSession     *sql.Stmt
	stmtSaveAccount      *sql.Stmt
	stmtGetAccount       *sql.Stmt
	stmtSaveOrder        *sql.Stmt
	stmtGetOrder         *sql.Stmt
	stmtUpdateOrderStat  *sql.Stmt
	stmtListOrders       *sql.Stmt
	stmtAppendLog        *sql.Stmt
	stmtListLogs         *sql.Stmt
	stmtGetKV            *sql.Stmt
	stmtSetKV            *sql.Stmt
}

// LogEntry 是一条应用日志。
type LogEntry struct {
	ID    int64     `json:"id"`
	TS    time.Time `json:"ts"`
	Level string    `json:"level"`
	Tag   string    `json:"tag"`
	Msg   string    `json:"msg"`
}

const schema = `
CREATE TABLE IF NOT EXISTS session (
    token     TEXT PRIMARY KEY,
    user_id   TEXT NOT NULL DEFAULT '',
    phone     TEXT NOT NULL DEFAULT '',
    expire_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS account (
    phone    TEXT PRIMARY KEY,
    password TEXT NOT NULL DEFAULT '',
    extra    TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS "order" (
    id         TEXT PRIMARY KEY,
    device_id  TEXT NOT NULL DEFAULT '',
    goods_id   TEXT NOT NULL DEFAULT '',
    status     TEXT NOT NULL DEFAULT '',
    amount     TEXT NOT NULL DEFAULT '',
    raw        TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS log (
    id    INTEGER PRIMARY KEY AUTOINCREMENT,
    ts    INTEGER NOT NULL DEFAULT 0,
    level TEXT NOT NULL DEFAULT '',
    tag   TEXT NOT NULL DEFAULT '',
    msg   TEXT NOT NULL DEFAULT ''
);
CREATE TABLE IF NOT EXISTS kv (
    k TEXT PRIMARY KEY,
    v TEXT NOT NULL DEFAULT ''
);
`

// Open 打开（必要时创建）SQLite 数据库并完成建表与语句预编译。
func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, errs.Wrap(errs.Unknown, fmt.Errorf("打开数据库失败: %w", err))
	}
	// 单文件 SQLite 用单连接串行化写入，避免并发写锁冲突。
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)

	if _, err := db.Exec("PRAGMA busy_timeout = 5000;"); err != nil {
		_ = db.Close()
		return nil, errs.Wrap(errs.Unknown, fmt.Errorf("设置 busy_timeout 失败: %w", err))
	}
	if _, err := db.Exec("PRAGMA journal_mode = WAL;"); err != nil {
		_ = db.Close()
		return nil, errs.Wrap(errs.Unknown, fmt.Errorf("设置 journal_mode 失败: %w", err))
	}

	s := &Store{db: db, opTimeout: defaultOpTimeout}
	// 版本化迁移：建表 + 记账，可在旧库上幂等升级。
	if err := s.runMigrations(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := s.prepare(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) prepare() error {
	stmts := []struct {
		dst **sql.Stmt
		q   string
	}{
		{&s.stmtSaveSession, `INSERT INTO session(token,user_id,phone,expire_at) VALUES(?,?,?,?)
			ON CONFLICT(token) DO UPDATE SET user_id=excluded.user_id, phone=excluded.phone, expire_at=excluded.expire_at`},
		{&s.stmtGetSession, `SELECT token,user_id,phone,expire_at FROM session WHERE token=?`},
		{&s.stmtGetLatestSession, `SELECT token,user_id,phone,expire_at FROM session ORDER BY expire_at DESC LIMIT 1`},
		{&s.stmtClearSession, `DELETE FROM session WHERE token=?`},
		{&s.stmtSaveAccount, `INSERT INTO account(phone,password,extra) VALUES(?,?,?)
			ON CONFLICT(phone) DO UPDATE SET password=excluded.password, extra=excluded.extra`},
		{&s.stmtGetAccount, `SELECT password,extra FROM account WHERE phone=?`},
		{&s.stmtSaveOrder, `INSERT INTO "order"(id,device_id,goods_id,status,amount,raw,created_at) VALUES(?,?,?,?,?,?,?)
			ON CONFLICT(id) DO UPDATE SET device_id=excluded.device_id, goods_id=excluded.goods_id,
			status=excluded.status, amount=excluded.amount, raw=excluded.raw, created_at=excluded.created_at`},
		{&s.stmtGetOrder, `SELECT id,device_id,goods_id,status,amount,raw,created_at FROM "order" WHERE id=?`},
		{&s.stmtUpdateOrderStat, `UPDATE "order" SET status=? WHERE id=?`},
		{&s.stmtListOrders, `SELECT id,device_id,goods_id,status,amount,raw,created_at FROM "order" ORDER BY created_at DESC, id DESC LIMIT ?`},
		{&s.stmtAppendLog, `INSERT INTO log(ts,level,tag,msg) VALUES(?,?,?,?)`},
		{&s.stmtListLogs, `SELECT id,ts,level,tag,msg FROM log ORDER BY id DESC LIMIT ?`},
		{&s.stmtGetKV, `SELECT v FROM kv WHERE k=?`},
		{&s.stmtSetKV, `INSERT INTO kv(k,v) VALUES(?,?)
			ON CONFLICT(k) DO UPDATE SET v=excluded.v`},
	}
	for _, st := range stmts {
		ps, err := s.db.Prepare(st.q)
		if err != nil {
			return errs.Wrap(errs.Unknown, fmt.Errorf("预编译语句失败: %w", err))
		}
		*st.dst = ps
	}
	return nil
}

// opCtx 从后台派生一个带默认超时的 context。
func (s *Store) opCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), s.opTimeout)
}

// Close 关闭所有预编译语句与数据库连接。
func (s *Store) Close() error {
	var firstErr error
	for _, stmt := range []*sql.Stmt{
		s.stmtSaveSession, s.stmtGetSession, s.stmtGetLatestSession, s.stmtClearSession,
		s.stmtSaveAccount, s.stmtGetAccount,
		s.stmtSaveOrder, s.stmtGetOrder, s.stmtUpdateOrderStat, s.stmtListOrders,
		s.stmtAppendLog, s.stmtListLogs,
		s.stmtGetKV, s.stmtSetKV,
	} {
		if stmt != nil {
			if err := stmt.Close(); err != nil && firstErr == nil {
				firstErr = err
			}
		}
	}
	if err := s.db.Close(); err != nil && firstErr == nil {
		firstErr = err
	}
	if firstErr != nil {
		return errs.Wrap(errs.Unknown, firstErr)
	}
	return nil
}

// SaveSession 写入（或更新）会话。
func (s *Store) SaveSession(sess model.Session) error {
	ctx, cancel := s.opCtx()
	defer cancel()
	_, err := s.stmtSaveSession.ExecContext(ctx, sess.Token, sess.UserID, sess.Phone, sess.ExpireAt.Unix())
	if err != nil {
		return errs.Wrap(errs.Unknown, fmt.Errorf("保存 session 失败: %w", err))
	}
	return nil
}

// GetSession 按 token 查询会话；不存在返回 (nil, nil)。
func (s *Store) GetSession(token string) (*model.Session, error) {
	ctx, cancel := s.opCtx()
	defer cancel()
	var (
		sess     model.Session
		expireAt int64
	)
	err := s.stmtGetSession.QueryRowContext(ctx, token).Scan(&sess.Token, &sess.UserID, &sess.Phone, &expireAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, errs.Wrap(errs.Unknown, fmt.Errorf("查询 session 失败: %w", err))
	}
	sess.ExpireAt = time.Unix(expireAt, 0)
	return &sess, nil
}

// GetLatestSession 返回 expire_at 最大的会话（用于冷启动恢复登录态）
func (s *Store) GetLatestSession() (*model.Session, error) {
	ctx, cancel := s.opCtx()
	defer cancel()
	var (
		sess     model.Session
		expireAt int64
	)
	err := s.stmtGetLatestSession.QueryRowContext(ctx).
		Scan(&sess.Token, &sess.UserID, &sess.Phone, &expireAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, errs.Wrap(errs.Unknown, fmt.Errorf("查询最新 session 失败: %w", err))
	}
	sess.ExpireAt = time.Unix(expireAt, 0)
	return &sess, nil
}

// ClearSession 删除指定 token 的会话。
func (s *Store) ClearSession(token string) error {
	ctx, cancel := s.opCtx()
	defer cancel()
	if _, err := s.stmtClearSession.ExecContext(ctx, token); err != nil {
		return errs.Wrap(errs.Unknown, fmt.Errorf("清除 session 失败: %w", err))
	}
	return nil
}

// SaveAccount 写入（或更新）账号。
func (s *Store) SaveAccount(phone, password, extra string) error {
	ctx, cancel := s.opCtx()
	defer cancel()
	if _, err := s.stmtSaveAccount.ExecContext(ctx, phone, password, extra); err != nil {
		return errs.Wrap(errs.Unknown, fmt.Errorf("保存账号失败: %w", err))
	}
	return nil
}

// GetAccount 按手机号查询账号；不存在返回 ("", "", nil)。
func (s *Store) GetAccount(phone string) (password, extra string, err error) {
	ctx, cancel := s.opCtx()
	defer cancel()
	err = s.stmtGetAccount.QueryRowContext(ctx, phone).Scan(&password, &extra)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", nil
	}
	if err != nil {
		return "", "", errs.Wrap(errs.Unknown, fmt.Errorf("查询账号失败: %w", err))
	}
	return password, extra, nil
}

// SaveOrder 写入（或更新）订单。
func (s *Store) SaveOrder(order model.TradeOrder) error {
	if order.CreatedAt.IsZero() {
		order.CreatedAt = time.Now()
	}
	raw, err := marshalRaw(order.Raw, order)
	if err != nil {
		return errs.Wrap(errs.Unknown, fmt.Errorf("序列化订单原始体失败: %w", err))
	}
	ctx, cancel := s.opCtx()
	defer cancel()
	_, err = s.stmtSaveOrder.ExecContext(ctx,
		order.OrderID, order.DeviceID, order.GoodsID, order.Status, order.Amount, raw, order.CreatedAt.Unix())
	if err != nil {
		return errs.Wrap(errs.Unknown, fmt.Errorf("保存订单失败: %w", err))
	}
	return nil
}

// GetOrder 按 id 查询订单；不存在返回 (nil, nil)。
func (s *Store) GetOrder(id string) (*model.TradeOrder, error) {
	ctx, cancel := s.opCtx()
	defer cancel()
	row := s.stmtGetOrder.QueryRowContext(ctx, id)
	order, err := scanOrder(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, errs.Wrap(errs.Unknown, fmt.Errorf("查询订单失败: %w", err))
	}
	return order, nil
}

// UpdateOrderStatus 更新订单状态。
func (s *Store) UpdateOrderStatus(id, status string) error {
	ctx, cancel := s.opCtx()
	defer cancel()
	if _, err := s.stmtUpdateOrderStat.ExecContext(ctx, status, id); err != nil {
		return errs.Wrap(errs.Unknown, fmt.Errorf("更新订单状态失败: %w", err))
	}
	return nil
}

// ListOrders 按创建时间倒序返回最近 limit 条订单。
func (s *Store) ListOrders(limit int) ([]model.TradeOrder, error) {
	if limit <= 0 {
		limit = 50
	}
	ctx, cancel := s.opCtx()
	defer cancel()
	rows, err := s.stmtListOrders.QueryContext(ctx, limit)
	if err != nil {
		return nil, errs.Wrap(errs.Unknown, fmt.Errorf("查询订单列表失败: %w", err))
	}
	defer rows.Close()

	var out []model.TradeOrder
	for rows.Next() {
		order, err := scanOrder(rows)
		if err != nil {
			return nil, errs.Wrap(errs.Unknown, fmt.Errorf("解析订单行失败: %w", err))
		}
		out = append(out, *order)
	}
	if err := rows.Err(); err != nil {
		return nil, errs.Wrap(errs.Unknown, fmt.Errorf("遍历订单失败: %w", err))
	}
	return out, nil
}

// AppendLog 追加一条日志，ts 自动取当前时间。
func (s *Store) AppendLog(level, tag, msg string) error {
	ctx, cancel := s.opCtx()
	defer cancel()
	if _, err := s.stmtAppendLog.ExecContext(ctx, time.Now().Unix(), level, tag, msg); err != nil {
		return errs.Wrap(errs.Unknown, fmt.Errorf("写入日志失败: %w", err))
	}
	return nil
}

// ListLogs 按 id 倒序返回最近 limit 条日志。
func (s *Store) ListLogs(limit int) ([]LogEntry, error) {
	if limit <= 0 {
		limit = 100
	}
	ctx, cancel := s.opCtx()
	defer cancel()
	rows, err := s.stmtListLogs.QueryContext(ctx, limit)
	if err != nil {
		return nil, errs.Wrap(errs.Unknown, fmt.Errorf("查询日志列表失败: %w", err))
	}
	defer rows.Close()

	var out []LogEntry
	for rows.Next() {
		var (
			e  LogEntry
			ts int64
		)
		if err := rows.Scan(&e.ID, &ts, &e.Level, &e.Tag, &e.Msg); err != nil {
			return nil, errs.Wrap(errs.Unknown, fmt.Errorf("解析日志行失败: %w", err))
		}
		e.TS = time.Unix(ts, 0)
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, errs.Wrap(errs.Unknown, fmt.Errorf("遍历日志失败: %w", err))
	}
	return out, nil
}

// GetKV 按 key 读取字符串值；不存在返回 ("", false, nil)。
func (s *Store) GetKV(key string) (string, bool, error) {
	ctx, cancel := s.opCtx()
	defer cancel()
	var v string
	err := s.stmtGetKV.QueryRowContext(ctx, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, errs.Wrap(errs.Unknown, fmt.Errorf("查询 kv 失败: %w", err))
	}
	return v, true, nil
}

// SetKV 写入（或更新）一个 key 的字符串值。
func (s *Store) SetKV(key, val string) error {
	ctx, cancel := s.opCtx()
	defer cancel()
	if _, err := s.stmtSetKV.ExecContext(ctx, key, val); err != nil {
		return errs.Wrap(errs.Unknown, fmt.Errorf("写入 kv 失败: %w", err))
	}
	return nil
}

// marshalRaw 优先序列化 order.Raw；为空时退化为序列化整个订单结构。
func marshalRaw(raw map[string]any, fallback any) (string, error) {
	var payload any = raw
	if len(raw) == 0 {
		payload = fallback
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// rowScanner 抽象 *sql.Row 与 *sql.Rows 的 Scan。
type rowScanner interface {
	Scan(dest ...any) error
}

// scanOrder 从一行读取订单。
func scanOrder(row rowScanner) (*model.TradeOrder, error) {
	var (
		order     model.TradeOrder
		raw       string
		createdAt int64
	)
	if err := row.Scan(&order.OrderID, &order.DeviceID, &order.GoodsID, &order.Status, &order.Amount, &raw, &createdAt); err != nil {
		return nil, err
	}
	order.CreatedAt = time.Unix(createdAt, 0)
	if raw != "" {
		m := map[string]any{}
		if err := json.Unmarshal([]byte(raw), &m); err == nil {
			order.Raw = m
		}
	}
	return &order, nil
}
