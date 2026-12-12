package biz

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/xingchentye/PangGuaiReCore/internal/errs"
	"github.com/xingchentye/PangGuaiReCore/internal/transport"
)

// reservedKeys 是 reqJSON 中的保留键，不进入 form 透传。
var reservedKeys = map[string]bool{
	"path":    true,
	"method":  true,
	"headers": true,
	"risk":    true,
	"form":    true,
}

func isRiskPath(p string) bool {
	switch p {
	case "/goods/water/unlock", "/goods/shower/unlock", "/trade/create", "/trade/preview/v4", "/trade/order/start":
		return true
	}
	return false
}

// goodsSnapshot 返回当前配置与最近一次 GoodsDetail 缓存的快照。
func (e *Core) goodsSnapshot() (transport.Config, goodsInfo) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.cfg, e.goodsCtx
}

// fallbackStr 当 req[k] 缺失或为空时用 v 回填（v 为空则不动）。
func fallbackStr(req map[string]any, k, v string) {
	if v == "" {
		return
	}
	if toString(req[k]) == "" {
		req[k] = v
	}
}

// cacheGoods 从 /goods/normal/details 的 data 解析关键字段并写。
func (e *Core) cacheGoods(data any) {
	m, ok := data.(map[string]any)
	if !ok {
		return
	}
	g := goodsInfo{
		GoodsID:      toString(m["goodsId"]),
		Imei:         toString(m["imei"]),
		MachineID:    toString(m["machineId"]),
		ShopID:       toString(m["shopId"]),
		OrgID:        toString(m["orgId"]),
		CategoryCode: toString(m["categoryCode"]),
	}
	e.mu.Lock()
	e.goodsCtx = g
	e.mu.Unlock()
}

// fillUnlockDefaults 回填出水风控所需：imei/categoryCode 来自缓存。
func (e *Core) fillUnlockDefaults(req map[string]any) {
	cfg, gc := e.goodsSnapshot()
	fallbackStr(req, "imei", gc.Imei)
	fallbackStr(req, "categoryCode", gc.CategoryCode)
	fallbackStr(req, "lat", cfg.Lat)
	fallbackStr(req, "lng", cfg.Lng)
}

// fillPayChannelDefaults 回填后付渠道查询所需：imei/shopId/good。
func (e *Core) fillPayChannelDefaults(req map[string]any) {
	_, gc := e.goodsSnapshot()
	fallbackStr(req, "imei", gc.Imei)
	fallbackStr(req, "shopId", gc.ShopID)
	fallbackStr(req, "goodsCategory", gc.CategoryCode)
	fallbackStr(req, "useTicket", "1")
}

// fillRiskCheckDefaults 回填风控位置预检所需：categoryCode/imei。
func (e *Core) fillRiskCheckDefaults(req map[string]any) {
	_, gc := e.goodsSnapshot()
	fallbackStr(req, "categoryCode", gc.CategoryCode)
	fallbackStr(req, "imei", gc.Imei)
	fallbackStr(req, "orgId", gc.OrgID)
}

// fillAfterPaySettleDefaults 回填后付结算单创建所需：imei/shopId。
func (e *Core) fillAfterPaySettleDefaults(req map[string]any) {
	_, gc := e.goodsSnapshot()
	fallbackStr(req, "imei", gc.Imei)
	fallbackStr(req, "shopId", gc.ShopID)
	fallbackStr(req, "goodsCategory", gc.CategoryCode)
	fallbackStr(req, "useTicket", "1")
}

// normalizePath 保证 path 带前导 "/"（transport 用 BaseURL）
func normalizePath(p string) string {
	if p == "" {
		return p
	}
	if !strings.HasPrefix(p, "/") {
		return "/" + p
	}
	return p
}

// parseObject 解析门面入参为 map，保留数字精度（UseNumber）。
func parseObject(s string) (map[string]any, error) {
	if strings.TrimSpace(s) == "" {
		return map[string]any{}, nil
	}
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return nil, err
	}
	if m == nil {
		m = map[string]any{}
	}
	return m, nil
}

// buildForm 把非保留键透传为 form 字段，并合并嵌套的 form 对象。
func buildForm(req map[string]any) url.Values {
	form := url.Values{}
	for k, v := range req {
		if reservedKeys[k] {
			continue
		}
		form.Set(k, toString(v))
	}
	if fv, ok := req["form"]; ok {
		if fm, ok := fv.(map[string]any); ok {
			for k, v := range fm {
				form.Set(k, toString(v))
			}
		}
	}
	return form
}

// parseHeaders 解析保留键 headers 为 map[string]string。
func parseHeaders(req map[string]any) map[string]string {
	h := map[string]string{}
	hv, ok := req["headers"]
	if !ok {
		return h
	}
	switch m := hv.(type) {
	case map[string]any:
		for k, v := range m {
			h[k] = toString(v)
		}
	case map[string]string:
		for k, v := range m {
			h[k] = v
		}
	}
	return h
}

// codeIsZero 宽松解析 code 字段为数字（成功返回 true）。
func codeIsZero(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case bool:
		return t
	case json.Number:
		f, err := t.Float64()
		return err == nil && f == 0
	case float64:
		return t == 0
	case int:
		return t == 0
	case string:
		s := strings.TrimSpace(strings.ToLower(t))
		if s == "" || s == "ok" || s == "success" || s == "true" {
			return true
		}
		f, err := strconv.ParseFloat(s, 64)
		return err == nil && f == 0
	default:
		return false
	}
}

// parseBody 解析统一响应包裹 {code,msg,data,...}。
func parseBody(body []byte) (data any, code any, msg string, hasCode bool) {
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, nil, "", false
	}
	msg, _ = m["msg"].(string)
	if c, ok := m["code"]; ok {
		return m["data"], c, msg, true
	}
	return m, nil, msg, false
}

// toString 把任意 JSON 值转为字符串（对象/数组走 JSON 编码）。
func toString(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case bool:
		if t {
			return "true"
		}
		return "false"
	case json.Number:
		return t.String()
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	default:
		b, err := json.Marshal(v)
		if err == nil {
			return string(b)
		}
		return fmt.Sprint(v)
	}
}

// boolVal 宽松解析 bool（bool / 字符串 / 数字）。
func boolVal(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		s := strings.ToLower(strings.TrimSpace(t))
		return s == "true" || s == "1" || s == "yes" || s == "on"
	case json.Number:
		f, err := t.Float64()
		return err == nil && f != 0
	case float64:
		return t != 0
	case int:
		return t != 0
	}
	return false
}

// reply 是门面统一返回结构。
type reply struct {
	OK           bool   `json:"ok"`
	Data         any    `json:"data,omitempty"`
	Code         any    `json:"code,omitempty"`
	Msg          string `json:"msg,omitempty"`
	RetryAfterMs int64  `json:"retryAfterMs,omitempty"`
	MessageKey   string `json:"messageKey,omitempty"`
}

func marshalReply(r reply) string {
	b, err := json.Marshal(r)
	if err != nil {
		return `{"ok":false,"code":"ENCODE_ERR","msg":"响应编码失败"}`
	}
	return string(b)
}

func replyOK(data any) string {
	return marshalReply(reply{OK: true, Data: data})
}

func replyErr(code any, msg string) string {
	return marshalReply(reply{OK: false, Code: code, Msg: msg, MessageKey: messageKeyFor(code)})
}

func replyNoInit() string {
	return replyErr("NO_INIT", "内核未初始化，请先调用 Init")
}

func replyFromErr(e *errs.Error) string {
	if e == nil {
		return replyOK(nil)
	}
	return replyErr(int(e.Code), e.Msg)
}

// replyRateLimited 构造限流命中的统一响应（含 retryAfterMs）。
func replyRateLimited(retryMs int64) string {
	return marshalReply(reply{
		OK:           false,
		Code:         "RATE_LIMITED",
		Msg:          "下单频控冷却中，请稍后再试",
		RetryAfterMs: retryMs,
		MessageKey:   messageKeyFor("RATE_LIMITED"),
	})
}

// messageKeyFor 为业务错误码生成稳定的 messageKey（成功为 "ok"）。
func messageKeyFor(code any) string {
	if code == nil {
		return "ok"
	}
	return fmt.Sprintf("biz.%v", code)
}
