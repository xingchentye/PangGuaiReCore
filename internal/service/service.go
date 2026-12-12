// Package service 是内核的强类型领域服务层（A 的核心）。
package service

import (
	"context"
	"net/url"
	"time"

	"github.com/xingchentye/PangGuaiReCore/internal/store"
	"github.com/xingchentye/PangGuaiReCore/internal/transport"
)

// Goods 是设备/商品上下文快照（来自最近一次 GoodsDetail 缓存）。
type Goods struct {
	GoodsID      string
	Imei         string
	MachineID    string
	ShopID       string
	OrgID        string
	CategoryCode string
}

// Client 是 service 层依赖的运行时抽象（由 biz.Core 实现）。
type Client interface {
	// DoJSON 执行一次签名请求并返回解析后的 data（与旧引擎 call() 语义一致）。
	DoJSON(ctx context.Context, method, path string, form url.Values, headers map[string]string, risk bool) (any, error)
	// Home 确保 userHome 已就绪（同 token 只调用一次）。
	Home(ctx context.Context) error
	// Goods 返回当前设备/商品上下文快照。
	Goods() Goods
	// Config 返回 transport 配置。
	Config() transport.Config
	// CacheGoods 用 GoodsDetail 的 data 刷新商品缓存。
	CacheGoods(data any)
	// Repo 返回持久化仓储。
	Repo() store.Repository
	// CheckGuard 判断下单类 endpoint 是否允许发起（限流/冷却）。
	CheckGuard(path, key string) (bool, time.Duration)
	// NoteRateLimited 标记下单类 endpoint 命中频控冷却。
	NoteRateLimited(path, key string)
}

// FirstNonEmpty 返回第一个非空字符串。
func FirstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
