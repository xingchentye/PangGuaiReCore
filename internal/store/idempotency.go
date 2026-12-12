package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/xingchentye/PangGuaiReCore/internal/errs"
)

// GetIdempotent 读取某幂等键在 since 之后缓存的 result。
func (s *Store) GetIdempotent(key string, since time.Time) (result string, ok bool, err error) {
	ctx, cancel := s.opCtx()
	defer cancel()
	var created int64
	err = s.db.QueryRowContext(ctx,
		`SELECT result,created_at FROM idempotency WHERE key=?`, key).Scan(&result, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, errs.Wrap(errs.Unknown, fmt.Errorf("读取幂等记录失败: %w", err))
	}
	if time.Unix(created, 0).Before(since) {
		return "", false, nil
	}
	return result, true, nil
}

// SaveIdempotent 写入/覆盖幂等键结果（created_at=now）。
func (s *Store) SaveIdempotent(key, result string) error {
	ctx, cancel := s.opCtx()
	defer cancel()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO idempotency(key,result,created_at) VALUES(?,?,?)
		 ON CONFLICT(key) DO UPDATE SET result=excluded.result, created_at=excluded.created_at`,
		key, result, time.Now().Unix())
	if err != nil {
		return errs.Wrap(errs.Unknown, fmt.Errorf("写入幂等记录失败: %w", err))
	}
	return nil
}

// PruneIdempotent 清理早于 cutoff 的幂等记录。
func (s *Store) PruneIdempotent(cutoff time.Time) error {
	ctx, cancel := s.opCtx()
	defer cancel()
	_, err := s.db.ExecContext(ctx, `DELETE FROM idempotency WHERE created_at < ?`, cutoff.Unix())
	if err != nil {
		return errs.Wrap(errs.Unknown, fmt.Errorf("清理幂等记录失败: %w", err))
	}
	return nil
}
