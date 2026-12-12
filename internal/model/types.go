// Package model 定义胖乖生活扫码热水的数据模型。
package model

import (
	"encoding/json"
	"time"
)

// Session 登录会话。
type Session struct {
	Token    string    `json:"token"`
	UserID   string    `json:"userId"`
	Phone    string    `json:"phone"`
	ExpireAt time.Time `json:"expireAt"`
}

// decodeLoose 把 data 同时解析到强类型 v 和宽松 map m。
func decodeLoose(data []byte, v any) (map[string]any, error) {
	if err := json.Unmarshal(data, v); err != nil {
		return nil, err
	}
	m := map[string]any{}
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return m, nil
}

// ScanInfo 扫码结果（ScanV2Bean 的宽松映射）。
type ScanInfo struct {
	Raw    json.RawMessage `json:"-"`
	Fields map[string]any  `json:"-"`

	DeviceID   *string `json:"deviceId,omitempty"`
	DeviceNo   *string `json:"deviceNo,omitempty"`
	GoodsID    *string `json:"goodsId,omitempty"`
	GoodsType  *string `json:"goodsType,omitempty"`
	ShopID     *string `json:"shopId,omitempty"`
	Price      *string `json:"price,omitempty"`
	Name       *string `json:"name,omitempty"`
	DeviceType *string `json:"deviceType,omitempty"`
	DeviceName *string `json:"deviceName,omitempty"`
}

// UnmarshalJSON 实现宽松解析：任意 JSON 都不会失败。
func (s *ScanInfo) UnmarshalJSON(data []byte) error {
	type alias ScanInfo
	var a alias
	m, err := decodeLoose(data, &a)
	if err != nil {
		return err
	}
	*s = ScanInfo(a)
	s.Raw = append(json.RawMessage(nil), data...)
	s.Fields = m
	return nil
}

// DeviceStart 设备启动信息（queryDeviceStart 结果）。
type DeviceStart struct {
	Raw map[string]any `json:"-"`

	DeviceID   *string `json:"deviceId,omitempty"`
	DeviceNo   *string `json:"deviceNo,omitempty"`
	Online     *bool   `json:"online,omitempty"`
	Status     *string `json:"status,omitempty"`
	DeviceType *string `json:"deviceType,omitempty"`
}

func (d *DeviceStart) UnmarshalJSON(data []byte) error {
	type alias DeviceStart
	var a alias
	m, err := decodeLoose(data, &a)
	if err != nil {
		return err
	}
	*d = DeviceStart(a)
	d.Raw = m
	return nil
}

// UnlockResult 出水/解锁结果（waterUnlock / showerUnlock 结果）。
type UnlockResult struct {
	Raw map[string]any `json:"-"`

	Success *bool   `json:"success,omitempty"`
	OrderID *string `json:"orderId,omitempty"`
	Code    *string `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
}

func (u *UnlockResult) UnmarshalJSON(data []byte) error {
	type alias UnlockResult
	var a alias
	m, err := decodeLoose(data, &a)
	if err != nil {
		return err
	}
	*u = UnlockResult(a)
	u.Raw = m
	return nil
}

// WaterSync 用量同步信息（waterSync / showerSync 结果）。
type WaterSync struct {
	Raw map[string]any `json:"-"`

	OrderID  *string `json:"orderId,omitempty"`
	Used     *string `json:"used,omitempty"`
	Duration *string `json:"duration,omitempty"`
	Amount   *string `json:"amount,omitempty"`
	Status   *string `json:"status,omitempty"`
}

func (w *WaterSync) UnmarshalJSON(data []byte) error {
	type alias WaterSync
	var a alias
	m, err := decodeLoose(data, &a)
	if err != nil {
		return err
	}
	*w = WaterSync(a)
	w.Raw = m
	return nil
}

// TradeOrder 交易订单（/trade/create 结果或本地订单记录）。
type TradeOrder struct {
	Raw map[string]any `json:"-"`

	OrderID   string    `json:"orderId,omitempty"`
	DeviceID  string    `json:"deviceId,omitempty"`
	GoodsID   string    `json:"goodsId,omitempty"`
	Status    string    `json:"status,omitempty"`
	Amount    string    `json:"amount,omitempty"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
}

func (t *TradeOrder) UnmarshalJSON(data []byte) error {
	type alias TradeOrder
	var a alias
	m, err := decodeLoose(data, &a)
	if err != nil {
		return err
	}
	*t = TradeOrder(a)
	t.Raw = m
	return nil
}

// PayParam 支付参数：Channel 渠道（alipay / wechat）
type PayParam struct {
	Channel   string          `json:"channel"`
	OrderInfo json.RawMessage `json:"orderInfo,omitempty"`
	Raw       map[string]any  `json:"-"`
}

func (p *PayParam) UnmarshalJSON(data []byte) error {
	type alias PayParam
	var a alias
	m, err := decodeLoose(data, &a)
	if err != nil {
		return err
	}
	*p = PayParam(a)
	p.Raw = m
	return nil
}

// OrderStatus 订单状态回查结果（afterPay 结果）。
type OrderStatus struct {
	Raw map[string]any `json:"-"`

	OrderID *string `json:"orderId,omitempty"`
	Status  *string `json:"status,omitempty"`
	Paid    *bool   `json:"paid,omitempty"`
	Amount  *string `json:"amount,omitempty"`
	Message *string `json:"message,omitempty"`
}

func (o *OrderStatus) UnmarshalJSON(data []byte) error {
	type alias OrderStatus
	var a alias
	m, err := decodeLoose(data, &a)
	if err != nil {
		return err
	}
	*o = OrderStatus(a)
	o.Raw = m
	return nil
}
