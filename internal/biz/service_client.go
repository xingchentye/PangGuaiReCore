package biz

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/xingchentye/PangGuaiReCore/internal/errs"
	"github.com/xingchentye/PangGuaiReCore/internal/service"
	"github.com/xingchentye/PangGuaiReCore/internal/store"
	"github.com/xingchentye/PangGuaiReCore/internal/transport"
)

// 编译期断言：Core 满足 service.Client。
var _ service.Client = (*Core)(nil)

// DoJSON 供 service 层调用：执行一次请求并返回 data/错误。
func (e *Core) DoJSON(ctx context.Context, method, path string, form url.Values, headers map[string]string, risk bool) (any, error) {
	cctx := ctx
	if cctx == nil {
		cctx = context.Background()
	}
	if _, hasDeadline := cctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		cctx, cancel = context.WithTimeout(cctx, requestTimeout)
		defer cancel()
	}
	data, cerr := e.callCtx(cctx, method, path, form, headers, risk)
	if cerr != nil {
		return nil, cerr
	}
	return data, nil
}

// Home 确保已绑定 userHome（best-effort，不阻断）。
func (e *Core) Home(_ context.Context) error {
	e.ensureHome()
	return nil
}

// Goods 返回最近一次 GoodsDetail 缓存快照。
func (e *Core) Goods() service.Goods {
	_, gc := e.goodsSnapshot()
	return service.Goods{
		GoodsID:      gc.GoodsID,
		Imei:         gc.Imei,
		MachineID:    gc.MachineID,
		ShopID:       gc.ShopID,
		OrgID:        gc.OrgID,
		CategoryCode: gc.CategoryCode,
	}
}

// Config 返回当前传输配置快照。
func (e *Core) Config() transport.Config {
	cfg, _ := e.goodsSnapshot()
	return cfg
}

// CacheGoods 写入 GoodsDetail 缓存。
func (e *Core) CacheGoods(data any) { e.cacheGoods(data) }

// Repo 返回本地仓储（store 实现了 store.Repository）。
func (e *Core) Repo() store.Repository {
	e.mu.RLock()
	st := e.st
	e.mu.RUnlock()
	if st == nil {
		return nil
	}
	return st
}

// CheckGuard 询问下单类限流守卫是否放行（并返回下次允许时间）。
func (e *Core) CheckGuard(path, key string) (bool, time.Duration) {
	e.mu.RLock()
	hx := e.hx
	e.mu.RUnlock()
	if hx == nil {
		return true, 0
	}
	return hx.CheckGuard(path, key)
}

// NoteRateLimited 记录一次限流命中（进入冷却）。
func (e *Core) NoteRateLimited(path, key string) {
	e.mu.RLock()
	hx := e.hx
	e.mu.RUnlock()
	if hx != nil {
		hx.NoteRateLimited(path, key)
	}
}

// replyFromError 把任意 error 转成统一 reply（优先按 *errs.Erro）
func replyFromError(err error) string {
	if err == nil {
		return replyOK(nil)
	}
	var ee *errs.Error
	if errors.As(err, &ee) {
		return replyFromErr(ee)
	}
	return replyErr("ERROR", err.Error())
}
