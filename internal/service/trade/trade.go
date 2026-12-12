// Package trade 提供交易域的强类型服务：支付渠道、下单、支付后结算、支付状态。
package trade

import (
	"context"
	"net/http"
	"net/url"

	"github.com/xingchentye/PangGuaiReCore/internal/protocol"
	"github.com/xingchentye/PangGuaiReCore/internal/service"
)

// Service 是交易域服务。
type Service struct{ c service.Client }

// New 构造交易域服务。
func New(c service.Client) *Service { return &Service{c: c} }

// Channels 后付可用支付渠道（/payChannelRoute/afterPay）。
func (s *Service) Channels(ctx context.Context, form url.Values) (any, error) {
	if err := s.c.Home(ctx); err != nil {
		return nil, err
	}
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathPayChannelAfter, form, nil, false)
}

// Create 创建订单（/trade/create，带风控）。
func (s *Service) Create(ctx context.Context, form url.Values, riskHeaders map[string]string) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathTradeCreate, form, riskHeaders, true)
}

// AfterPay 支付后结算（POST /order/afterPay/creating）。
func (s *Service) AfterPay(ctx context.Context, req protocol.AfterPayReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathAfterPay, req.ToForm(), nil, false)
}

// AfterPaySettle 结算（同端点，携带结算表单）。
func (s *Service) AfterPaySettle(ctx context.Context, req protocol.AfterPayReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathAfterPay, req.ToForm(), nil, false)
}

// PayStatus 支付状态查询（/order/pay_status）。
func (s *Service) PayStatus(ctx context.Context, form url.Values) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathOrderPayStatus, form, nil, false)
}
