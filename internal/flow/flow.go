// Package flow 是编排层：仅组合 service（及少量纯协议工具），不含 HTTP 细节。
package flow

import (
	"strconv"
	"strings"

	"github.com/xingchentye/PangGuaiReCore/internal/service"
)

// Flows 汇总各业务流程（构造后复用）。
type Flows struct {
	C service.Client
}

// New 构造编排集合。
func New(c service.Client) *Flows { return &Flows{C: c} }

// NeedAdOrCoupon 表示抵扣后仍需看广告/用券（映射为对外 code=NEED_AD_OR）
type NeedAdOrCoupon struct {
	Msg  string
	Data map[string]any
}

// Error 实现 error 接口。
func (e *NeedAdOrCoupon) Error() string { return e.Msg }

// RateLimited 表示下单类请求处于限流冷却中。
type RateLimited struct {
	RetryAfterMs int64
}

// Error 实现 error 接口。
func (e *RateLimited) Error() string { return "下单频控冷却中，请稍后再试" }

// toString 宽松把任意 JSON 值转为字符串。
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
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(t), 'f', -1, 32)
	case int:
		return strconv.Itoa(t)
	case int64:
		return strconv.FormatInt(t, 10)
	default:
		return ""
	}
}

// boolVal 宽松解析布尔值。
func boolVal(v any) bool {
	switch t := v.(type) {
	case bool:
		return t
	case string:
		s := strings.TrimSpace(strings.ToLower(t))
		return s == "1" || s == "true" || s == "yes" || s == "on"
	case float64:
		return t != 0
	case int:
		return t != 0
	case int64:
		return t != 0
	default:
		return false
	}
}

// floatVal 宽松把任意 JSON 值转为 float64（失败为 0）。
func floatVal(v any) float64 {
	switch t := v.(type) {
	case int:
		return float64(t)
	case int64:
		return float64(t)
	case float64:
		return t
	default:
		f, _ := strconv.ParseFloat(toString(v), 64)
		return f
	}
}

// firstNonEmptyStr 返回第一个非空字符串。
func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
