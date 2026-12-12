// Package welfare 提供权益/营销/福利域的强类型服务：收银营销、广告任务、任务奖励、。
package welfare

import (
	"context"
	"net/http"

	"github.com/xingchentye/PangGuaiReCore/internal/protocol"
	"github.com/xingchentye/PangGuaiReCore/internal/service"
)

// Service 是权益域服务。
type Service struct{ c service.Client }

// New 构造权益域服务。
func New(c service.Client) *Service { return &Service{c: c} }

// CashierMarketing 收银台营销列表（POST）。
func (s *Service) CashierMarketing(ctx context.Context, req protocol.CashierMarketingReq) (any, error) {
	if err := s.c.Home(ctx); err != nil {
		return nil, err
	}
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathCashierMarketing, req.ToForm(), nil, false)
}

// CashierAdTasks 广告任务列表（收银台广告位 supportPosition=5）。
func (s *Service) CashierAdTasks(ctx context.Context) (any, error) {
	gc := s.c.Goods()
	cfg := s.c.Config()
	req := protocol.TaskListReq{SupportPosition: "5", DeviceID: cfg.OAID}
	_ = gc
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathTaskList, req.ToForm(), nil, false)
}

// CashierAdTasksData 取广告任务 data（失败时返回空数组）
func (s *Service) CashierAdTasksData(ctx context.Context) any {
	data, err := s.CashierAdTasks(ctx)
	if err != nil || data == nil {
		return []any{}
	}
	return data
}

// TaskList 任务列表（通用）。
func (s *Service) TaskList(ctx context.Context, req protocol.TaskListReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathTaskList, req.ToForm(), nil, false)
}

// RewardTask 领取任务奖励。
func (s *Service) RewardTask(ctx context.Context, req protocol.TaskRewardReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathTaskGetReward, req.ToForm(), nil, false)
}

// TaskCompleted 标记任务完成。
func (s *Service) TaskCompleted(ctx context.Context, req protocol.TaskRewardReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathTaskCompleted, req.ToForm(), nil, false)
}

// QueryTaskByType 按类型查询任务。
func (s *Service) QueryTaskByType(ctx context.Context, req protocol.TaskRewardReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathTaskQueryByType, req.ToForm(), nil, false)
}

// UsableCoupons 可用券查询。
func (s *Service) UsableCoupons(ctx context.Context, req protocol.UsableCouponsReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathActivationUserVoucher, req.ToForm(), nil, false)
}

// CouponDetail 券详情。
func (s *Service) CouponDetail(ctx context.Context, req protocol.CouponDetailReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathCouponDetail, req.ToForm(), nil, false)
}

// WaterQuota 水定额。
func (s *Service) WaterQuota(ctx context.Context, req protocol.WaterQuotaReq) (any, error) {
	if err := s.c.Home(ctx); err != nil {
		return nil, err
	}
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathWaterQuotaActive, req.ToForm(), nil, false)
}

// IntegralRate 积分消耗比率（GET）。
func (s *Service) IntegralRate(ctx context.Context, req protocol.IntegralReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodGet, protocol.PathIntegralConsumeRate, req.ToForm(), nil, false)
}

// IntegralConfig 积分配置（GET）。
func (s *Service) IntegralConfig(ctx context.Context, req protocol.IntegralReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodGet, protocol.PathIntegralConfig, req.ToForm(), nil, false)
}

// IntegralFreq 积分频次（GET）。
func (s *Service) IntegralFreq(ctx context.Context, req protocol.IntegralReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodGet, protocol.PathIntegralFreqForAccount, req.ToForm(), nil, false)
}
