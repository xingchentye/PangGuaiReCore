package errs

import (
	"errors"
	"net/http"

	"github.com/xingchentye/PangGuaiReCore/internal/apperr"
	"github.com/xingchentye/PangGuaiReCore/internal/protocol"
)

// 本文件把 errs 的数字错误码转发为 apperr 的字符串错误码。

// apperrCode 把数字码映射为统一字符串业务码。
func apperrCode(c Code) string {
	switch c {
	case OK:
		return protocol.CodeOK
	case NetErr, SignErr:
		return protocol.CodeNetwork
	case TokenExpired:
		return protocol.CodeUnauthorized
	case NeedAdOrCoupon:
		return protocol.CodeNeedAdOrCoupon
	case BizErr, DeviceOffline, NoBalance, NeedCardCheck, PayFail:
		return protocol.CodeBusiness
	default:
		return protocol.CodeUnknown
	}
}

// statusForCode 返回错误码建议的 HTTP 状态。
func statusForCode(c Code) int {
	switch c {
	case TokenExpired:
		return http.StatusUnauthorized
	case NetErr, SignErr:
		return http.StatusBadGateway
	default:
		return http.StatusOK
	}
}

// ToApperr 把 *errs.Error 转发为 *apperr.Error（nil 安全）。
func ToApperr(e *Error) *apperr.Error {
	if e == nil {
		return nil
	}
	return &apperr.Error{
		Code:       apperrCode(e.Code),
		HTTPStatus: statusForCode(e.Code),
		Msg:        e.Msg,
		Cause:      e.Cause,
	}
}

// Bridge 把一个 error（可能为 *errs.Error）转发为统一 *apperr.Error。
func Bridge(err error) *apperr.Error {
	if err == nil {
		return nil
	}
	var e *Error
	if errors.As(err, &e) {
		return ToApperr(e)
	}
	return apperr.Wrap(protocol.CodeUnknown, err)
}
