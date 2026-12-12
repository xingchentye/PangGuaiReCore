package biz

import (
	"context"
	"errors"
	"net/url"
	"strconv"

	"github.com/xingchentye/PangGuaiReCore/internal/device"
	"github.com/xingchentye/PangGuaiReCore/internal/flow"
	"github.com/xingchentye/PangGuaiReCore/internal/promo"
)

// firstNonEmptyStr 返回第一个非空字符串。
func firstNonEmptyStr(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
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

// fillMarketingDefaults 回填 queryCashierMarketingList。
func (e *Core) fillMarketingDefaults(req map[string]any) {
	cfg, gc := e.goodsSnapshot()
	if toString(req[promo.FieldOs]) == "" {
		req[promo.FieldOs] = promo.OsAndroid
	}
	if toString(req[promo.FieldDeviceId]) == "" && cfg.OAID != "" {
		req[promo.FieldDeviceId] = cfg.OAID
	}
	if toString(req[promo.FieldGoodsCategory]) == "" {
		req[promo.FieldGoodsCategory] = promo.CategoryCodeWater // "04"。
	}
	if toString(req[promo.FieldShopId]) == "" {
		req[promo.FieldShopId] = firstNonEmptyStr(gc.OrgID, gc.ShopID) // 必须 Long：优先 orgId。
	}
	fallbackStr(req, promo.FieldGoodsId, gc.GoodsID)
}

// CashierMarketing 后付付款方式列表（cashierMarketing/queryCa）
func (e *Core) CashierMarketing(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	e.fillMarketingDefaults(req)
	data, cerr := e.do(req, promo.PathCashierMarketing, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// fillAdTaskDefaults 回填 task/list 所需：supportPosition。
func (e *Core) fillAdTaskDefaults(req map[string]any) {
	cfg, _ := e.goodsSnapshot()
	if toString(req[promo.FieldSupportPosition]) == "" {
		req[promo.FieldSupportPosition] = promo.SupportPositionCashier
	}
	if toString(req[promo.FieldDeviceId]) == "" && cfg.OAID != "" {
		req[promo.FieldDeviceId] = cfg.OAID
	}
}

// CashierAdTasks 收银台广告任务列表（task/list）。
func (e *Core) CashierAdTasks(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	e.fillAdTaskDefaults(req)
	data, cerr := e.do(req, promo.PathTaskList, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// cashierAdTasksData 内部复用：取广告任务 data（失败返回空数组）。
func (e *Core) cashierAdTasksData() any {
	req := map[string]any{}
	e.fillAdTaskDefaults(req)
	data, cerr := e.do(req, promo.PathTaskList, false, device.AdjustNoop)
	if cerr != nil {
		return []any{}
	}
	return data
}

// TaskCenter 只读任务映射门面：调 task/list(supportPosition="5")
func (e *Core) TaskCenter(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	e.fillAdTaskDefaults(req)
	data, cerr := e.do(req, promo.PathTaskList, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	mapped := promo.MapTaskItems(promo.TaskItems(data))
	// 过滤掉「看视频/看广告」类任务：不展示、不领取（isVideo 过滤后恒为 false）。
	tasks := make([]promo.TaskItem, 0, len(mapped))
	for _, it := range mapped {
		if it.IsVideo {
			continue
		}
		tasks = append(tasks, it)
	}
	return replyOK(map[string]any{"tasks": tasks})
}

// RewardTask 领取任务奖励（task/getTaskReward）。
func (e *Core) RewardTask(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	data, cerr := e.do(req, promo.PathTaskGetReward, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// QueryTaskByType 按 taskCode 查任务详情（task/queryByType）。
func (e *Core) QueryTaskByType(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	data, cerr := e.do(req, promo.PathTaskQueryByType, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// fillUsableCouponsDefaults 回填 userVoucherCoupon 所需：。
func (e *Core) fillUsableCouponsDefaults(req map[string]any) {
	_, gc := e.goodsSnapshot()
	fallbackStr(req, promo.FieldShopId, gc.OrgID)
	fallbackStr(req, promo.FieldCategoryCode, gc.CategoryCode)
	fallbackStr(req, promo.FieldGoodsId, gc.GoodsID)
}

// UsableCoupons 用户可用券/资产（activation/userVoucherCoupo）
func (e *Core) UsableCoupons(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	e.fillUsableCouponsDefaults(req)
	data, cerr := e.do(req, promo.PathActivationUserVoucherCoupon, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// adjustCouponDetail 把入参 taskCode 改写为大写键 "TASK"（服务端字段名）。
func adjustCouponDetail(req map[string]any, form url.Values) {
	if v := toString(req["taskCode"]); v != "" {
		form.Set(promo.FieldTask, v)
		form.Del("taskCode")
	} else if v := toString(req[promo.FieldTask]); v != "" {
		form.Set(promo.FieldTask, v)
	}
}

// CouponDetail 券详情（couponDetail）。
func (e *Core) CouponDetail(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	data, cerr := e.do(req, promo.PathCouponDetail, false, adjustCouponDetail)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// fillWaterQuotaDefaults 回填 waterQuota/getActive 所需：。
func (e *Core) fillWaterQuotaDefaults(req map[string]any) {
	_, gc := e.goodsSnapshot()
	fallbackStr(req, promo.FieldShopId, firstNonEmptyStr(gc.OrgID, gc.ShopID))
	fallbackStr(req, promo.FieldCategoryCode, gc.CategoryCode)
}

// WaterQuota 免费水额度判定（waterQuota/getActive）。
func (e *Core) WaterQuota(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	e.fillWaterQuotaDefaults(req)
	data, cerr := e.do(req, promo.PathWaterQuotaActive, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// getJSON 执行一次 GET 只读请求（带同样头签名，参数拼 query）。
func (e *Core) getJSON(req map[string]any, defPath string) string {
	req["method"] = "GET"
	data, cerr := e.do(req, defPath, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// IntegralRate 当日积分消耗比率（GET integralUmp/consumeInteg）
func (e *Core) IntegralRate(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	return e.getJSON(req, promo.PathIntegralConsumeRate)
}

// IntegralConfig 积分配置（GET integralUmp/config，无参）。
func (e *Core) IntegralConfig(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	return e.getJSON(req, promo.PathIntegralConfig)
}

// IntegralFreq 账号积分频次（GET integralUmp/integralFreqFo）
func (e *Core) IntegralFreq(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	return e.getJSON(req, promo.PathIntegralFreq)
}

// FreeUnlock 免费出水：委托 flow.FreeUnlockFlow。
func (e *Core) FreeUnlock(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	res, ferr := e.flows.FreeUnlockFlow(context.Background(), req)
	if ferr != nil {
		var needAd *flow.NeedAdOrCoupon
		if errors.As(ferr, &needAd) {
			// 对外统一用数值业务码 1009，messageKey 仍标识 NEED_AD_OR_COUPON。
			return marshalReply(reply{
				OK:         false,
				Code:       1009,
				Msg:        needAd.Msg,
				Data:       needAd.Data,
				MessageKey: "biz.NO_FREE_QUOTA",
			})
		}
		var rl *flow.RateLimited
		if errors.As(ferr, &rl) {
			return replyRateLimited(rl.RetryAfterMs)
		}
		return replyFromError(ferr)
	}
	return replyOK(res)
}
