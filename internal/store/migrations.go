package store

import (
	"context"
	"fmt"

	"github.com/xingchentye/PangGuaiReCore/internal/errs"
)

// migration 是一个版本化的数据库迁移单元。
type migration struct {
	version int
	name    string
	sql     string
}

// migrations 是全部迁移，按 version 升序。
var migrations = []migration{
	{version: 1, name: "base_schema", sql: schema},
	{
		version: 2,
		name:    "idempotency_and_migrations",
		sql: `CREATE TABLE IF NOT EXISTS idempotency (
    key        TEXT PRIMARY KEY,
    result     TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL DEFAULT 0
);`,
	},
}

// runMigrations 建立 schema_migrations 记账表，并顺序应用未执行的迁移。
func (s *Store) runMigrations() error {
	ctx, cancel := s.opCtx()
	defer cancel()

	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
    version    INTEGER PRIMARY KEY,
    name       TEXT NOT NULL DEFAULT '',
    applied_at INTEGER NOT NULL DEFAULT 0
);`); err != nil {
		return errs.Wrap(errs.Unknown, fmt.Errorf("创建 schema_migrations 失败: %w", err))
	}

	applied, err := s.appliedVersions(ctx)
	if err != nil {
		return err
	}

	for _, m := range migrations {
		if applied[m.version] {
			continue
		}
		if _, err := s.db.ExecContext(ctx, m.sql); err != nil {
			return errs.Wrap(errs.Unknown, fmt.Errorf("应用迁移 v%d(%s) 失败: %w", m.version, m.name, err))
		}
		if _, err := s.db.ExecContext(ctx,
			`INSERT OR IGNORE INTO schema_migrations(version,name,applied_at) VALUES(?,?,strftime('%s','now'))`,
			m.version, m.name); err != nil {
			return errs.Wrap(errs.Unknown, fmt.Errorf("记账迁移 v%d 失败: %w", m.version, err))
		}
	}
	return nil
}

// appliedVersions 读取已应用的迁移版本集合。
func (s *Store) appliedVersions(ctx context.Context) (map[int]bool, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, errs.Wrap(errs.Unknown, fmt.Errorf("读取迁移版本失败: %w", err))
	}
	defer rows.Close()
	out := map[int]bool{}
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, errs.Wrap(errs.Unknown, fmt.Errorf("扫描迁移版本失败: %w", err))
		}
		out[v] = true
	}
	return out, rows.Err()
}

// SchemaVersion 返回当前已应用的最高迁移版本（供诊断/测试）。
func (s *Store) SchemaVersion() (int, error) {
	ctx, cancel := s.opCtx()
	defer cancel()
	var v int
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM schema_migrations`).Scan(&v)
	if err != nil {
		return 0, errs.Wrap(errs.Unknown, fmt.Errorf("读取 schema 版本失败: %w", err))
	}
	return v, nil
}
