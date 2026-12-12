// Package errs 定义胖乖生活内核的统一错误码与错误类型。
package errs

import (
	"errors"
	"fmt"
	"net/http"
)

// Code 业务错误码。
type Code int

const (
	OK            Code = 0    // 成功。
	NetErr        Code = 1001 // 网络错误。
	SignErr       Code = 1002 // 签名/校验错误。
	TokenExpired  Code = 1003 // 登录态失效。
	BizErr        Code = 1004 // 业务错误。
	DeviceOffline Code = 1005 // 设备离线。
	NoBalance     Code = 1006 // 余额不足。
	NeedCardCheck Code = 1007 // 需要水卡校验。
	PayFail       Code = 1008 // 支付失败。
	// NeedAdOrCoupon：解锁后金额仍大于 0。
	NeedAdOrCoupon Code = 1009
	Unknown        Code = 9999 // 未知错误。
)

// String 返回错误码名称，便于日志。
func (c Code) String() string {
	switch c {
	case OK:
		return "OK"
	case NetErr:
		return "NetErr"
	case SignErr:
		return "SignErr"
	case TokenExpired:
		return "TokenExpired"
	case BizErr:
		return "BizErr"
	case DeviceOffline:
		return "DeviceOffline"
	case NoBalance:
		return "NoBalance"
	case NeedCardCheck:
		return "NeedCardCheck"
	case PayFail:
		return "PayFail"
	case NeedAdOrCoupon:
		return "NeedAdOrCoupon"
	default:
		return "Unknown"
	}
}

// Error 统一错误类型，携带错误码、消息与可选的底层原因。
type Error struct {
	Code  Code
	Msg   string
	Cause error
}

// Error 实现 error 接口。
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Cause != nil {
		return fmt.Sprintf("[%d %s] %s: %v", e.Code, e.Code, e.Msg, e.Cause)
	}
	return fmt.Sprintf("[%d %s] %s", e.Code, e.Code, e.Msg)
}

// Unwrap 支持 errors.Is / errors.As 链式解包。
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// Errf 构造带格式化消息的 *Error。
func Errf(code Code, format string, args ...any) *Error {
	return &Error{Code: code, Msg: fmt.Sprintf(format, args...)}
}

// Wrap 用给定错误码包装底层错误。
func Wrap(code Code, cause error) *Error {
	if cause == nil {
		return &Error{Code: code}
	}
	return &Error{Code: code, Msg: cause.Error(), Cause: cause}
}

// Is 判断 err 是否为指定错误码的 *Error。
func Is(err error, code Code) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.Code == code
	}
	return false
}

// FromHttp 把 HTTP 状态码 + 响应体映射为 *Error。
func FromHttp(status int, body []byte) *Error {
	msg := string(body)
	if status == http.StatusUnauthorized {
		return &Error{Code: TokenExpired, Msg: msg}
	}
	return &Error{Code: BizErr, Msg: msg}
}
