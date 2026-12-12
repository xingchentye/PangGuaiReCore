// Package httpx 在 internal/transport 之上提供横切网络能力： - 重。
package httpx

import (
	"context"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/xingchentye/PangGuaiReCore/internal/logx"
	"github.com/xingchentye/PangGuaiReCore/internal/protocol"
	"github.com/xingchentye/PangGuaiReCore/internal/transport"
)

// Options 控制 httpx 的横切策略。
type Options struct {
	QueryRetries      int           // GET/查询类重试次数（不含首次），默认 2。
	BackoffBase       time.Duration // 指数退避基数，默认 200ms。
	MinInterval       time.Duration // 下单类同 key 最小间隔，默认 0（不改变单次行为）
	RateLimitCooldown time.Duration // 命中频控后的冷却时长，默认 30s。
	RateLimitMsg      string        // 触发冷却的服务端文案。
	MaxBackoff        time.Duration // 退避上限，默认 2s。
}

// DefaultOptions 返回默认策略。
func DefaultOptions() Options {
	return Options{
		QueryRetries:      2,
		BackoffBase:       200 * time.Millisecond,
		MinInterval:       0,
		RateLimitCooldown: 30 * time.Second,
		RateLimitMsg:      protocol.MsgRateLimited,
		MaxBackoff:        2 * time.Second,
	}
}

// normalize 用默认值补齐零值字段。
func (o Options) normalize() Options {
	d := DefaultOptions()
	if o.RateLimitMsg == "" {
		o.RateLimitMsg = d.RateLimitMsg
	}
	if o.RateLimitCooldown <= 0 {
		o.RateLimitCooldown = d.RateLimitCooldown
	}
	if o.BackoffBase <= 0 {
		o.BackoffBase = d.BackoffBase
	}
	if o.MaxBackoff <= 0 {
		o.MaxBackoff = d.MaxBackoff
	}
	if o.QueryRetries < 0 {
		o.QueryRetries = 0
	}
	return o
}

// Client 是带重试/限流/单飞的 HTTP 执行器。
type Client struct {
	tc    *transport.Client
	opt   Options
	guard *guard
	sf    *singleflight
	log   logx.Logger
}

// New 构造 Client；log 可为 nil（为空实现）。
func New(tc *transport.Client, opt Options) *Client {
	return &Client{
		tc:    tc,
		opt:   opt.normalize(),
		guard: newGuard(opt.normalize()),
		sf:    newSingleflight(),
		log:   logx.Nop{},
	}
}

// SetLogger 注入结构化日志器。
func (c *Client) SetLogger(l logx.Logger) {
	if l != nil {
		c.log = l
	}
}

// Transport 返回底层 transport.Client。
func (c *Client) Transport() *transport.Client { return c.tc }

// Do 执行一次请求，按策略做重试。
func (c *Client) Do(ctx context.Context, method, path string, form url.Values, extraHeaders map[string]string, risk *transport.RiskData) (int, []byte, error) {
	retries := 0
	if strings.EqualFold(method, "GET") {
		retries = c.opt.QueryRetries
	}
	var (
		status int
		body   []byte
		err    error
	)
	for attempt := 0; ; attempt++ {
		status, body, err = c.doOnce(ctx, method, path, form, extraHeaders, risk)
		retryable := err != nil || status >= 500
		if !retryable || attempt >= retries || ctx.Err() != nil {
			return status, body, err
		}
		if !sleepBackoff(ctx, c.opt.BackoffBase, c.opt.MaxBackoff, attempt) {
			return status, body, ctx.Err()
		}
	}
}

// doOnce 执行单次请求。
func (c *Client) doOnce(ctx context.Context, method, path string, form url.Values, extraHeaders map[string]string, risk *transport.RiskData) (int, []byte, error) {
	resp, body, err := c.tc.Do(ctx, method, path, form, extraHeaders, risk)
	if resp != nil {
		return resp.StatusCode, body, err
	}
	return 0, body, err
}

// CheckGuard 判断某下单类 key 当前是否允许发起，返回 (是否允许, 需等待时长)。
func (c *Client) CheckGuard(path, key string) (bool, time.Duration) {
	return c.guard.allow(guardKey(path, key))
}

// NoteRateLimited 标记某 key 命中频控，进入冷却。
func (c *Client) NoteRateLimited(path, key string) {
	c.guard.markRateLimited(guardKey(path, key))
}

// NextAllowedAt 返回某 key 最早可再次发起的时刻。
func (c *Client) NextAllowedAt(path, key string) time.Time {
	return c.guard.nextAllowedAt(guardKey(path, key))
}

// DoSingleflight 以 key 对并发调用去重；返回 (结果, 错误, 是否与其他调用共享)。
func (c *Client) DoSingleflight(key string, fn func() (any, error)) (any, error, bool) {
	return c.sf.Do(key, fn)
}

// guardKey 组装限流键（按端点命名空间隔离）。
func guardKey(path, key string) string { return path + "|" + key }

// sleepBackoff 指数退避等待；返回 false 表示 ctx 被取消。
func sleepBackoff(ctx context.Context, base, max time.Duration, attempt int) bool {
	d := base << attempt
	if d > max {
		d = max
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}

type guardEntry struct {
	last          time.Time
	cooldownUntil time.Time
}

type guard struct {
	mu       sync.Mutex
	min      time.Duration
	cooldown time.Duration
	m        map[string]*guardEntry
}

func newGuard(opt Options) *guard {
	return &guard{min: opt.MinInterval, cooldown: opt.RateLimitCooldown, m: map[string]*guardEntry{}}
}

func (g *guard) entry(key string) *guardEntry {
	e, ok := g.m[key]
	if !ok {
		e = &guardEntry{}
		g.m[key] = e
	}
	return e
}

// allow 判断是否允许发起；不允许时返回剩余等待时长。
func (g *guard) allow(key string) (bool, time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	e := g.entry(key)
	if now.Before(e.cooldownUntil) {
		return false, e.cooldownUntil.Sub(now)
	}
	if g.min > 0 && now.Before(e.last.Add(g.min)) {
		return false, e.last.Add(g.min).Sub(now)
	}
	return true, 0
}

// mark 记录一次成功发起时间。
func (g *guard) mark(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.entry(key).last = time.Now()
}

// markRateLimited 命中频控后进入冷却。
func (g *guard) markRateLimited(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	e := g.entry(key)
	e.last = now
	e.cooldownUntil = now.Add(g.cooldown)
}

// nextAllowedAt 返回最早可发起时刻。
func (g *guard) nextAllowedAt(key string) time.Time {
	g.mu.Lock()
	defer g.mu.Unlock()
	e := g.entry(key)
	if e.cooldownUntil.After(e.last) {
		return e.cooldownUntil
	}
	if g.min > 0 {
		return e.last.Add(g.min)
	}
	return e.last
}

// Mark 显式记录一次发起（供上层在真正发出后调用）。
func (c *Client) Mark(path, key string) { c.guard.mark(guardKey(path, key)) }

type sfCall struct {
	done chan struct{}
	val  any
	err  error
}

type singleflight struct {
	mu sync.Mutex
	m  map[string]*sfCall
}

func newSingleflight() *singleflight { return &singleflight{m: map[string]*sfCall{}} }

// Do 以 key 去重并发执行。
func (s *singleflight) Do(key string, fn func() (any, error)) (any, error, bool) {
	s.mu.Lock()
	if c, ok := s.m[key]; ok {
		s.mu.Unlock()
		<-c.done
		return c.val, c.err, true
	}
	c := &sfCall{done: make(chan struct{})}
	s.m[key] = c
	s.mu.Unlock()

	c.val, c.err = fn()
	close(c.done)

	s.mu.Lock()
	delete(s.m, key)
	s.mu.Unlock()
	return c.val, c.err, false
}
