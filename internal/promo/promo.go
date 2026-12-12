// Package promo 承载「看视频免费出水」相关只读接口的路径常量、字段名常量与 宽松 DTO。
package promo

import (
	"encoding/json"
	"strconv"
	"strings"
)

// 接口路径（biz 会归一化为带前导 "/"）。
const (
	// PathCashierMarketing 后付付款方式列表（含 type==1000 的“看视频”付）
	PathCashierMarketing = "/cashierMarketing/queryCashierMarketingList"
	// PathTaskList 收银台广告任务列表（supportPosition="5"）。
	PathTaskList = "/task/list"
	// PathTaskCompleted 标记任务完成（普通任务页）。
	PathTaskCompleted = "/task/completed"
	// PathTaskGetReward 领取任务奖励（返回券/积分发放明细）。
	PathTaskGetReward = "/task/getTaskReward"
	// PathTaskQueryByType 按 taskCode 查询任务详情。
	PathTaskQueryByType = "/task/queryByType"
	// PathCouponDetail 券详情（"TASK" 键为大写）。
	PathCouponDetail = "/couponDetail"
	// PathActivationUserVoucherCoupon 用户可用券/资产（userVouch）
	PathActivationUserVoucherCoupon = "/activation/userVoucherCoupon"
	// PathWaterQuotaActive 免费水额度判定。
	PathWaterQuotaActive = "/waterQuota/getActive"
	// PathIntegralConsumeRate 当日积分消耗比率（GET，无参）。
	PathIntegralConsumeRate = "/integralUmp/consumeIntegralRateForDay"
	// PathIntegralConfig 积分配置（GET，无参）。
	PathIntegralConfig = "/integralUmp/config"
	// PathIntegralFreq 账号积分频次（GET，query token）。
	PathIntegralFreq = "/integralUmp/integralFreqForAccount"
)

// 字段名常量（body 字段一律以常量命名，便于真机确认后统一调整）。
const (
	FieldGoodsCategory     = "goodsCategory"
	FieldShopId            = "shopId"
	FieldGoodsId           = "goodsId"
	FieldOs                = "os"
	FieldDeviceId          = "deviceId"
	FieldSupportPosition   = "supportPosition"
	FieldTaskCode          = "taskCode"
	FieldCouponId          = "couponId"
	FieldTask              = "TASK" // couponDetail 的 taskCode 键，大写。
	FieldCategoryCode      = "categoryCode"
	FieldIntegralRate      = "consumeIntegralRate"
	SupportPositionCashier = "5"  // 收银台广告任务位。
	OsAndroid              = "1"  // os 固定 "1"（Android）
	CategoryCodeWater      = "04" // 水/免费饮水类目代码（传 "4" 服务端返回空）
	MarketingTypeVideo     = 1000 // CashierMarketingBean.type == 1000 = 看视频。
	MarketingTypeFreeWater = 3001 // 免费饮水营销项（另有 4001 同义/近似，按 preferentialAmount>0 一并纳入）
	MarketingTypeWater2    = 4001 // 免费饮水营销项（备用类型）
)

// CashierMarketingBean 是后付付款方式项（宽松）。
type CashierMarketingBean struct {
	Type               int    `json:"type,omitempty"`
	ExtAttr            string `json:"extAttr,omitempty"`
	PreferentialAmount string `json:"preferentialAmount,omitempty"`
	Raw                map[string]any
	ExtendMap          ExtendMap
}

// ExtendMap 是 extAttr 反序列化后的扩展映射（IntegralTaskItemBea）
type ExtendMap struct {
	TaskCode string  `json:"taskCode,omitempty"`
	AddTaku  AddTaku `json:"addTaku,omitempty"`
}

// AddTaku 广告平台参数（android 段）。
type AddTaku struct {
	Android AndroidAd `json:"android,omitempty"`
}

// AndroidAd 是 taku 广告位参数（App 端 SDK 播放所需，核心只透传/回显）。
type AndroidAd struct {
	AdType    string `json:"adType,omitempty"`
	GromoreId string `json:"gromoreId,omitempty"`
	TakuId    string `json:"takuId,omitempty"`
}

// IntegralTaskItemBean 是 task/queryByType 返回的任务详情（宽松）。
type IntegralTaskItemBean struct {
	TaskCode  string    `json:"taskCode,omitempty"`
	AwardType string    `json:"awardType,omitempty"`
	AwardCode string    `json:"awardCode,omitempty"`
	ExtendMap ExtendMap `json:"extendMap,omitempty"`
	Raw       map[string]any
}

// TaskReward 是 task/getTaskReward 返回的单条奖励（awardType）
type TaskReward struct {
	AwardType   string `json:"awardType,omitempty"`
	AwardNumber string `json:"awardNumber,omitempty"`
	AwardAmount string `json:"awardAmount,omitempty"`
	AwardCode   string `json:"awardCode,omitempty"`
	Raw         map[string]any
}

// CouponDetailBean 是 couponDetail 返回的券详情（宽松）。
type CouponDetailBean struct {
	Reduce             string `json:"reduce,omitempty"`
	PreferentialAmount string `json:"preferentialAmount,omitempty"`
	Raw                map[string]any
}

// WaterQuotaEntry 是 waterQuota/getActive 返回的免费额度项（宽松）。
type WaterQuotaEntry struct {
	Show bool   `json:"show,omitempty"`
	Text string `json:"text,omitempty"`
	Raw  map[string]any
}

// ParseCashierMarketing 解析 queryCashierMarketingList。
func ParseCashierMarketing(data any) []CashierMarketingBean {
	arr, ok := data.([]any)
	if !ok {
		return nil
	}
	out := make([]CashierMarketingBean, 0, len(arr))
	for _, it := range arr {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		b := CashierMarketingBean{
			Type:               int(toFloat(m["type"])),
			ExtAttr:            looseStr(m["extAttr"]),
			PreferentialAmount: looseStr(m["preferentialAmount"]),
			Raw:                m,
		}
		b.ExtendMap = parseExtendMap(b.ExtAttr)
		out = append(out, b)
	}
	return out
}

// ParseTaskRewards 解析 task/getTaskReward 的 data（数组）为。
func ParseTaskRewards(data any) []TaskReward {
	arr, ok := data.([]any)
	if !ok {
		return nil
	}
	out := make([]TaskReward, 0, len(arr))
	for _, it := range arr {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, TaskReward{
			AwardType:   looseStr(m["awardType"]),
			AwardNumber: looseStr(m["awardNumber"]),
			AwardAmount: looseStr(m["awardAmount"]),
			AwardCode:   looseStr(m["awardCode"]),
			Raw:         m,
		})
	}
	return out
}

// ParseIntegralTaskItem 解析 task/queryByType 的 data（对）
func ParseIntegralTaskItem(data any) IntegralTaskItemBean {
	m, ok := data.(map[string]any)
	if !ok {
		return IntegralTaskItemBean{}
	}
	bean := IntegralTaskItemBean{
		TaskCode:  looseStr(m["taskCode"]),
		AwardType: looseStr(m["awardType"]),
		AwardCode: looseStr(m["awardCode"]),
		Raw:       m,
	}
	if em, ok := m["extendMap"].(map[string]any); ok {
		bean.ExtendMap = extendMapFromObject(em)
	} else if s := looseStr(m["extendMap"]); s != "" {
		bean.ExtendMap = parseExtendMap(s)
	}
	return bean
}

// ParseCouponDetail 解析 couponDetail 的 data（对象）为 Coup。
func ParseCouponDetail(data any) CouponDetailBean {
	m, ok := data.(map[string]any)
	if !ok {
		return CouponDetailBean{}
	}
	return CouponDetailBean{
		Reduce:             looseStr(m["reduce"]),
		PreferentialAmount: looseStr(m["preferentialAmount"]),
		Raw:                m,
	}
}

// ParseWaterQuota 解析 waterQuota/getActive 的 data 为 W。
func ParseWaterQuota(data any) WaterQuotaEntry {
	m, ok := data.(map[string]any)
	if !ok {
		return WaterQuotaEntry{}
	}
	show := false
	switch t := m["show"].(type) {
	case bool:
		show = t
	case string:
		show = strings.EqualFold(t, "true") || t == "1"
	case json.Number:
		f, _ := t.Float64()
		show = f != 0
	case float64:
		show = t != 0
	}
	return WaterQuotaEntry{Show: show, Text: looseStr(m["text"]), Raw: m}
}

// parseExtendMap 把 extAttr（JSON 字符串）解析为 ExtendMap。
func parseExtendMap(extAttr string) ExtendMap {
	s := strings.TrimSpace(extAttr)
	if s == "" {
		return ExtendMap{}
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return ExtendMap{}
	}
	return extendMapFromObject(m)
}

// extendMapFromObject 把已解析的扩展对象映射为 ExtendMap。
func extendMapFromObject(m map[string]any) ExtendMap {
	em := ExtendMap{TaskCode: looseStr(m["taskCode"])}
	if taku, ok := m["addTaku"].(map[string]any); ok {
		if andr, ok := taku["android"].(map[string]any); ok {
			em.AddTaku.Android = AndroidAd{
				AdType:    looseStr(andr["adType"]),
				GromoreId: looseStr(andr["gromoreId"]),
				TakuId:    looseStr(andr["takuId"]),
			}
		}
	}
	return em
}

// toFloat 宽松把任意 JSON 值转为 float64（失败为 0）。
func toFloat(v any) float64 {
	switch t := v.(type) {
	case json.Number:
		f, _ := t.Float64()
		return f
	case float64:
		return t
	case int:
		return float64(t)
	case int64:
		return float64(t)
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(t), 64)
		return f
	}
	return 0
}

// looseStr 把任意 JSON 值安全转为字符串。
func looseStr(v any) string {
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
		if err != nil {
			return ""
		}
		return string(b)
	}
}
