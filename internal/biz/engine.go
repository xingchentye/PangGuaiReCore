// Package biz 是业务适配层（adapter）：持有协议内核单例（配置、传输客户端、本地存储）
package biz

import (
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/xingchentye/PangGuaiReCore/internal/auth"
	"github.com/xingchentye/PangGuaiReCore/internal/errs"
	"github.com/xingchentye/PangGuaiReCore/internal/flow"
	"github.com/xingchentye/PangGuaiReCore/internal/httpx"
	"github.com/xingchentye/PangGuaiReCore/internal/model"
	"github.com/xingchentye/PangGuaiReCore/internal/store"
	"github.com/xingchentye/PangGuaiReCore/internal/transport"
)

// requestTimeout 单次网络请求超时。
const requestTimeout = 20 * time.Second

// defaultDBPath 未配置 DBPath 时的默认 SQLite 路径。
const defaultDBPath = "./pagui.db"

// Core 是协议内核的运行时状态。
type Core struct {
	mu       sync.RWMutex
	cli      *transport.Client
	hx       *httpx.Client // 重试/退避/限流/单飞统一横切外壳（含 e.cli）
	st       *store.Store
	flows    *flow.Flows
	cfg      transport.Config
	token    string
	goodsCtx goodsInfo // 最近一次 GoodsDetail 解析出的设备上下文（供风控默认值回填）
	ready    bool

	// userHome 会话上下文：官方 App 登录后必先调用一次 /user/userHome 绑定账。
	homeMu    sync.Mutex // 串行化首次 home 请求，避免并发重复调用。
	homeReady bool
	homeToken string
	homeAdID  string
	homeType  string
}

// goodsInfo 是 GoodsDetail 从 /goods/normal/details 解析。
type goodsInfo struct {
	GoodsID      string
	Imei         string
	MachineID    string
	ShopID       string
	OrgID        string
	CategoryCode string
}

// Engine 是包级内核单例（带读写锁，可安全并发调用）。
var Engine = &Core{}

// fileConfig 是 Init 接受的配置 JSON 结构。
type fileConfig struct {
	BaseURL          string `json:"BaseURL"`
	AppSecret        string `json:"AppSecret"`
	SecretB64        string `json:"SecretB64"`
	LocationSecret   string `json:"LocationSecret"`
	Version          string `json:"Version"`
	Channel          string `json:"Channel"`
	PhoneBrand       string `json:"PhoneBrand"`
	OAID             string `json:"OAID"`
	UserAgent        string `json:"UserAgent"`
	AppID            string `json:"AppID"`
	InterceptorOrder string `json:"InterceptorOrder"`
	Lat              string `json:"Lat"`
	Lng              string `json:"Lng"`
	DBPath           string `json:"DBPath"`
}

// Init 用配置 JSON 初始化内核；重复调用幂等替换（关闭旧库、重建客户端）。
func (e *Core) Init(cfgJSON string) string {
	var fc fileConfig
	if strings.TrimSpace(cfgJSON) != "" {
		if err := json.Unmarshal([]byte(cfgJSON), &fc); err != nil {
			return replyErr("CONFIG_ERR", "解析配置失败: "+err.Error())
		}
	}

	cfg := transport.NewDefaultConfig()
	if fc.BaseURL != "" {
		cfg.BaseURL = fc.BaseURL
	}
	if fc.SecretB64 != "" {
		s, err := transport.SecretFromB64(fc.SecretB64)
		if err != nil {
			return replyErr("CONFIG_ERR", "SecretB64 解码失败: "+err.Error())
		}
		cfg.AppSecret = s
	} else if fc.AppSecret != "" {
		cfg.AppSecret = fc.AppSecret
	}
	if fc.LocationSecret != "" {
		cfg.LocationSecret = fc.LocationSecret
	} else {
		// 风控密钥默认与 AppSecret 相同（真机确认口径）。
		cfg.LocationSecret = cfg.AppSecret
	}
	if fc.Version != "" {
		cfg.Version = fc.Version
	}
	if fc.Channel != "" {
		cfg.Channel = fc.Channel
	}
	if fc.PhoneBrand != "" {
		cfg.PhoneBrand = fc.PhoneBrand
	}
	if fc.OAID != "" {
		cfg.OAID = fc.OAID
	}
	if fc.UserAgent != "" {
		cfg.UserAgent = fc.UserAgent
	}
	if fc.AppID != "" {
		cfg.AppID = fc.AppID
	}
	if fc.InterceptorOrder != "" {
		cfg.InterceptorOrder = fc.InterceptorOrder
	}
	if fc.Lat != "" {
		cfg.Lat = fc.Lat
	}
	if fc.Lng != "" {
		cfg.Lng = fc.Lng
	}

	dbPath := fc.DBPath
	if dbPath == "" {
		dbPath = defaultDBPath
	}
	st, err := store.Open(dbPath)
	if err != nil {
		return replyErr("INIT_ERR", "打开数据库失败: "+err.Error())
	}

	cli := transport.NewClient(cfg, nil)
	e.mu.Lock()
	old := e.st
	e.cfg = cfg
	e.cli = cli
	e.hx = httpx.New(cli, httpx.DefaultOptions())
	e.flows = flow.New(e)
	e.st = st
	e.token = ""
	// 冷启动/进程重启后从本地 session 表恢复登录态：取 expire_at 最大的一条。
	if sess, lerr := st.GetLatestSession(); lerr == nil && sess != nil && sess.Token != "" {
		exp := sess.ExpireAt.Unix()
		if exp == 0 || sess.ExpireAt.After(time.Now()) {
			e.token = sess.Token
		}
	}
	e.goodsCtx = goodsInfo{}
	// 冷启动（含从 session 恢复 token）后需重新 userHome：homeReady 复位。
	e.homeReady = false
	e.homeToken = ""
	e.homeAdID = ""
	e.homeType = ""
	e.ready = true
	e.mu.Unlock()

	if old != nil {
		_ = old.Close()
	}

	return replyOK(map[string]any{
		"baseUrl": cfg.BaseURL,
		"dbPath":  dbPath,
		"version": cfg.Version,
	})
}

// ResetForTest 关闭并清空内核状态（仅供测试使用）。
func (e *Core) ResetForTest() {
	e.mu.Lock()
	old := e.st
	e.cli = nil
	e.hx = nil
	e.flows = nil
	e.st = nil
	e.token = ""
	e.homeReady = false
	e.homeToken = ""
	e.homeAdID = ""
	e.homeType = ""
	e.ready = false
	e.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
}

// isReady 判断内核是否可用。
func (e *Core) isReady() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.ready && e.cli != nil && e.st != nil
}

// ImportToken 注入外部已登录 token（免登录）：去空格后写入会话并复位 userHome。
func (e *Core) ImportToken(token string) string {
	token = strings.TrimSpace(token)
	// 兼容 JNI 层传来的 {"token":"..."} JSON；纯 token 直接使用。
	if strings.HasPrefix(token, "{") {
		var req struct {
			Token string `json:"token"`
		}
		if err := json.Unmarshal([]byte(token), &req); err == nil {
			token = strings.TrimSpace(req.Token)
		}
	}
	if token == "" {
		return `{"ok":false,"msg":"token 为空"}`
	}
	e.setToken(token, "", "")
	return replyOK(map[string]any{"token": token})
}

// setToken 记录登录态并持久化会话。
func (e *Core) setToken(token, userID, phone string) {
	e.mu.Lock()
	e.token = token
	e.homeReady = false
	e.homeToken = ""
	e.homeAdID = ""
	e.homeType = ""
	st := e.st
	e.mu.Unlock()
	if st != nil && token != "" {
		_ = st.SaveSession(model.Session{
			Token:    token,
			UserID:   userID,
			Phone:    phone,
			ExpireAt: time.Now().Add(7 * 24 * time.Hour),
		})
	}
}

// clearToken 清除登录态并删除本地会话。
func (e *Core) clearToken() {
	e.mu.Lock()
	token := e.token
	e.token = ""
	e.homeReady = false
	e.homeToken = ""
	e.homeAdID = ""
	e.homeType = ""
	st := e.st
	e.mu.Unlock()
	if st != nil && token != "" {
		_ = st.ClearSession(token)
	}
}

// userHomeCall 调用一次 /user/userHome（空表单，仅携带当前 token）。
func (e *Core) userHomeCall() (any, *errs.Error) {
	data, cerr := e.do(map[string]any{}, auth.PathUserHome, false, nil)
	if cerr != nil {
		return nil, cerr
	}
	adID, homeType := "", ""
	if m, ok := data.(map[string]any); ok {
		adID = toString(m["adId"])
		homeType = toString(m["homeType"])
	}
	e.mu.Lock()
	e.homeReady = true
	e.homeToken = e.token
	e.homeAdID = adID
	e.homeType = homeType
	e.mu.Unlock()
	return data, nil
}

// ensureHome 在任何会用到会话的操作前。
func (e *Core) ensureHome() {
	if e.homeDoneForCurrentToken() {
		return
	}
	e.homeMu.Lock()
	defer e.homeMu.Unlock()
	if e.homeDoneForCurrentToken() {
		return
	}
	e.mu.RLock()
	token := e.token
	e.mu.RUnlock()
	if token == "" {
		return
	}
	_, _ = e.userHomeCall()
}

// homeDoneForCurrentToken 判断当前 token 是否已完成 userHome。
func (e *Core) homeDoneForCurrentToken() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.homeReady && e.token != "" && e.homeToken == e.token
}

// UserHome 显式调用 /user/userHome。
func (e *Core) UserHome(_ string) string {
	if !e.isReady() {
		return replyNoInit()
	}
	data, cerr := e.userHomeCall()
	if cerr != nil {
		return replyFromErr(cerr)
	}
	// /user/userHome 返回 LoginBean（含顶层 token）
	if tok, uid, phone := auth.ExtractSession(data); tok != "" {
		e.setToken(tok, uid, phone)
	}
	return replyOK(data)
}

// noTokenPaths 登录类接口不注入旧 token（避免重复登录时携带过期 token）。
var noTokenPaths = map[string]bool{
	auth.PathSMSStart:      true,
	auth.PathSMSLogin:      true,
	auth.PathPasswordLogin: true,
	auth.PathThirdLogin:    true,
	auth.PathWechatLogin:   true,
	auth.PathAlipayLogin:   true,
	// 短信登录前的滑块验证码链路同样在登录前调用，公开无 token。
	auth.PathCaptchaIsNeed:   true,
	auth.PathCaptchaCheck:    true,
	auth.PathSendCodeCaptcha: true,
}
