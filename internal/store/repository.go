package store

import (
	"time"

	"github.com/xingchentye/PangGuaiReCore/internal/model"
)

// Repository 是本地持久化的抽象契约。
type Repository interface {
	// 会话。
	SaveSession(sess model.Session) error
	GetSession(token string) (*model.Session, error)
	GetLatestSession() (*model.Session, error)
	ClearSession(token string) error

	// 账号。
	SaveAccount(phone, password, extra string) error
	GetAccount(phone string) (password, extra string, err error)

	// 订单。
	SaveOrder(order model.TradeOrder) error
	GetOrder(id string) (*model.TradeOrder, error)
	UpdateOrderStatus(id, status string) error
	ListOrders(limit int) ([]model.TradeOrder, error)

	// 日志。
	AppendLog(level, tag, msg string) error
	ListLogs(limit int) ([]LogEntry, error)

	// KV。
	GetKV(key string) (string, bool, error)
	SetKV(key, val string) error

	// 幂等。
	GetIdempotent(key string, since time.Time) (string, bool, error)
	SaveIdempotent(key, result string) error
	PruneIdempotent(cutoff time.Time) error

	// 生命周期。
	Close() error
}

// 编译期断言：*Store 实现 Repository。
var _ Repository = (*Store)(nil)
