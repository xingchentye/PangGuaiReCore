// Package apperr 定义内核统一的应用错误模型。
package apperr

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/xingchentye/PangGuaiReCore/internal/protocol"
)

// Error 统一错误类型。
type Error struct {
	Code       string
	HTTPStatus int
	Msg        string
	Cause      error
}

// Error 实现 error 接口。
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Msg, e.Cause)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Msg)
}

// Unwrap 支持 errors.Is / errors.As。
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

// New 构造一个不带底层原因的错误。
func New(code, msg string) *Error {
	return &Error{Code: code, Msg: msg, HTTPStatus: statusFor(code)}
}

// Newf 构造带格式化消息的错误。
func Newf(code, format string, args ...any) *Error {
	return &Error{Code: code, Msg: fmt.Sprintf(format, args...), HTTPStatus: statusFor(code)}
}

// Wrap 用给定业务码包装底层原因。
func Wrap(code string, cause error) *Error {
	e := &Error{Code: code, HTTPStatus: statusFor(code)}
	if cause != nil {
		e.Msg = cause.Error()
		e.Cause = cause
	}
	return e
}

// Is 判断 err 是否为指定业务码的 *Error。
func Is(err error, code string) bool {
	var e *Error
	if errors.As(err, &e) {
		return e.Code == code
	}
	return false
}

// FromServer 依据服务端返回的 (code,msg) 映射为 *Error。
func FromServer(code int, msg string) *Error {
	switch code {
	case 0, 200:
		return nil
	case 2:
		return &Error{Code: protocol.CodeUnauthorized, HTTPStatus: http.StatusUnauthorized, Msg: msg}
	default:
		return &Error{Code: protocol.CodeBusiness, HTTPStatus: http.StatusOK, Msg: msg}
	}
}

// statusFor 返回业务码建议的 HTTP 状态。
func statusFor(code string) int {
	switch code {
	case protocol.CodeUnauthorized:
		return http.StatusUnauthorized
	case protocol.CodeNetwork:
		return http.StatusBadGateway
	case protocol.CodeRateLimited:
		return http.StatusTooManyRequests
	default:
		return http.StatusOK
	}
}
