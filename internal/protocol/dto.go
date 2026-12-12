package protocol

import (
	"encoding/json"
	"net/url"
)

// Values 是表单键值集合的类型别名，DTO 用它承载「未强类型化的透传字段」。
type Values = url.Values

// mergeExtra 把 extra 合并进 dst（extra 不覆盖已存在的强类型字段）。
func mergeExtra(dst url.Values, extra Values) url.Values {
	for k, vs := range extra {
		if _, exists := dst[k]; exists {
			continue
		}
		for _, v := range vs {
			dst.Add(k, v)
		}
	}
	return dst
}

// Envelope 是服务端返回的统一外层结构（宽松）。
type Envelope struct {
	OK         bool            `json:"ok"`
	Code       json.RawMessage `json:"code,omitempty"`
	Msg        string          `json:"msg,omitempty"`
	MessageKey string          `json:"messageKey,omitempty"`
	Data       json.RawMessage `json:"data,omitempty"`
}

// SMSLoginReq 短信登录请求。
type SMSLoginReq struct {
	Phone   string
	Code    string
	Channel string
	Extra   Values
}

// ToForm 组装表单。
func (r SMSLoginReq) ToForm() url.Values {
	v := url.Values{}
	if r.Phone != "" {
		v.Set("phone", r.Phone)
	}
	if r.Code != "" {
		v.Set("verify", r.Code)
	}
	if r.Channel != "" {
		v.Set("channel", r.Channel)
	}
	return mergeExtra(v, r.Extra)
}

// PasswordLoginReq 密码登录请求。
type PasswordLoginReq struct {
	Phone    string
	Password string
	Extra    Values
}

// ToForm 组装表单。
func (r PasswordLoginReq) ToForm() url.Values {
	v := url.Values{}
	if r.Phone != "" {
		v.Set("phone", r.Phone)
	}
	if r.Password != "" {
		v.Set("password", r.Password)
	}
	return mergeExtra(v, r.Extra)
}

// DeviceReq 是仅需透传少量键的设备类请求（scan/cardCheck/cardBind/d）
type DeviceReq struct {
	Path string
	Form Values
}

// ToForm 返回表单。
func (r DeviceReq) ToForm() url.Values {
	v := url.Values{}
	for k, vs := range r.Form {
		for _, s := range vs {
			v.Add(k, s)
		}
	}
	return v
}

// ScanReq 扫码请求。
type ScanReq struct {
	SN    string // 归一化后的设备 SN（由 device.AdjustScan 保证）
	Extra Values
}

// ToForm 组装表单（SN 键）。
func (r ScanReq) ToForm() url.Values {
	v := url.Values{}
	if r.SN != "" {
		v.Set("SN", r.SN)
	}
	return mergeExtra(v, r.Extra)
}

// WaterUnlockReq 出水解锁请求（水/淋浴共用）。
type WaterUnlockReq struct {
	SkuID      string
	Promotions string // JSON 字符串。
	Shower     bool
	Extra      Values
}

// ToForm 组装表单：严格遵守抓包契约。
func (r WaterUnlockReq) ToForm() url.Values {
	v := url.Values{}
	if r.SkuID != "" {
		v.Set("skuId", r.SkuID)
	}
	if r.Promotions != "" {
		v.Set("promotions", r.Promotions)
	}
	return mergeExtra(v, r.Extra)
}

// Path 返回水/淋浴对应的解锁端点。
func (r WaterUnlockReq) Path() string {
	if r.Shower {
		return PathShowerUnlock
	}
	return PathWaterUnlock
}

// WaterSyncReq 出水同步请求。
type WaterSyncReq struct {
	SkuID string
	Extra Values
}

// ToForm 组装表单。
func (r WaterSyncReq) ToForm() url.Values {
	v := url.Values{}
	if r.SkuID != "" {
		v.Set("skuId", r.SkuID)
	}
	return mergeExtra(v, r.Extra)
}

// WaterEndReq 结束用水请求。
type WaterEndReq struct {
	GoodsID string
	Extra   Values
}

// ToForm 组装表单。
func (r WaterEndReq) ToForm() url.Values {
	v := url.Values{}
	if r.GoodsID != "" {
		v.Set("goodsId", r.GoodsID)
	}
	return mergeExtra(v, r.Extra)
}

// GoodsDetailReq 商品详情请求。
type GoodsDetailReq struct {
	GoodsID string
	Extra   Values
}

// ToForm 组装表单。
func (r GoodsDetailReq) ToForm() url.Values {
	v := url.Values{}
	if r.GoodsID != "" {
		v.Set("goodsId", r.GoodsID)
	}
	return mergeExtra(v, r.Extra)
}

// AfterPayReq 支付后结算请求。
type AfterPayReq struct {
	OrderNo       string
	ShopID        string
	GoodsCategory string
	Imei          string
	UseTicket     string
	Extra         Values
}

// ToForm 组装表单。
func (r AfterPayReq) ToForm() url.Values {
	v := url.Values{}
	if r.GoodsCategory != "" {
		v.Set("goodsCategory", r.GoodsCategory)
	}
	if r.Imei != "" {
		v.Set("imei", r.Imei)
	}
	if r.OrderNo != "" {
		v.Set("orderNo", r.OrderNo)
	}
	if r.ShopID != "" {
		v.Set("shopId", r.ShopID)
	}
	if r.UseTicket != "" {
		v.Set("useTicket", r.UseTicket)
	}
	return mergeExtra(v, r.Extra)
}

// CashierMarketingReq 收银台营销列表请求。
type CashierMarketingReq struct {
	GoodsID       string
	ShopID        string
	GoodsCategory string
	Os            string
	DeviceID      string
	Extra         Values
}

// ToForm 组装表单。
func (r CashierMarketingReq) ToForm() url.Values {
	v := url.Values{}
	if r.GoodsID != "" {
		v.Set("goodsId", r.GoodsID)
	}
	if r.ShopID != "" {
		v.Set("shopId", r.ShopID)
	}
	if r.GoodsCategory != "" {
		v.Set("goodsCategory", r.GoodsCategory)
	}
	if r.Os != "" {
		v.Set("os", r.Os)
	}
	if r.DeviceID != "" {
		v.Set("deviceId", r.DeviceID)
	}
	return mergeExtra(v, r.Extra)
}

// TaskListReq 广告/任务列表请求。
type TaskListReq struct {
	SupportPosition string
	DeviceID        string
	Extra           Values
}

// ToForm 组装表单。
func (r TaskListReq) ToForm() url.Values {
	v := url.Values{}
	if r.SupportPosition != "" {
		v.Set("supportPosition", r.SupportPosition)
	}
	if r.DeviceID != "" {
		v.Set("deviceId", r.DeviceID)
	}
	return mergeExtra(v, r.Extra)
}

// TaskRewardReq 领取任务奖励请求。
type TaskRewardReq struct {
	TaskCode string
	Extra    Values
}

// ToForm 组装表单。
func (r TaskRewardReq) ToForm() url.Values {
	v := url.Values{}
	if r.TaskCode != "" {
		v.Set("taskCode", r.TaskCode)
	}
	return mergeExtra(v, r.Extra)
}

// UnlockData 是出水解锁返回的核心字段（宽松解析，未知字段存 Raw）。
type UnlockData struct {
	OrderNo string          `json:"orderNo,omitempty"`
	OrderID string          `json:"orderId,omitempty"`
	Amount  json.RawMessage `json:"amount,omitempty"`
	Raw     json.RawMessage `json:"-"`
}

// Decode 宽松解析 data 到 UnlockData，并保留原始字节。
func (u *UnlockData) Decode(data json.RawMessage) error {
	u.Raw = data
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, u)
}

// TaskRewardItem 是任务奖励条目。
type TaskRewardItem struct {
	AwardType   string          `json:"awardType,omitempty"`
	AwardNumber json.RawMessage `json:"awardNumber,omitempty"`
	AwardAmount json.RawMessage `json:"awardAmount,omitempty"`
	AwardCode   string          `json:"awardCode,omitempty"`
	Raw         json.RawMessage `json:"-"`
}

// UsableCouponsReq 可用券查询请求（/activation/userVoucherCo）
type UsableCouponsReq struct {
	ShopID       string
	CategoryCode string
	GoodsID      string
	Extra        Values
}

// ToForm 组装表单。
func (r UsableCouponsReq) ToForm() url.Values {
	v := url.Values{}
	if r.ShopID != "" {
		v.Set("shopId", r.ShopID)
	}
	if r.CategoryCode != "" {
		v.Set("categoryCode", r.CategoryCode)
	}
	if r.GoodsID != "" {
		v.Set("goodsId", r.GoodsID)
	}
	return mergeExtra(v, r.Extra)
}

// CouponDetailReq 券详情请求。
type CouponDetailReq struct {
	TaskCode string
	CouponID string
	Extra    Values
}

// ToForm 组装表单（taskCode 统一大写 TASK）。
func (r CouponDetailReq) ToForm() url.Values {
	v := url.Values{}
	if r.TaskCode != "" {
		v.Set("TASK", r.TaskCode)
	}
	if r.CouponID != "" {
		v.Set("couponId", r.CouponID)
	}
	return mergeExtra(v, r.Extra)
}

// WaterQuotaReq 水定额请求。
type WaterQuotaReq struct {
	ShopID       string
	CategoryCode string
	Extra        Values
}

// ToForm 组装表单。
func (r WaterQuotaReq) ToForm() url.Values {
	v := url.Values{}
	if r.ShopID != "" {
		v.Set("shopId", r.ShopID)
	}
	if r.CategoryCode != "" {
		v.Set("categoryCode", r.CategoryCode)
	}
	return mergeExtra(v, r.Extra)
}

// IntegralReq 积分相关 GET 请求。
type IntegralReq struct {
	Extra Values
}

// ToForm 组装表单。
func (r IntegralReq) ToForm() url.Values {
	v := url.Values{}
	return mergeExtra(v, r.Extra)
}
