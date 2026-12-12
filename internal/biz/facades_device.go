package biz

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/xingchentye/PangGuaiReCore/internal/device"
)

// Scan 扫码解析（动态字段透传）。
func (e *Core) Scan(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	data, cerr := e.do(req, device.PathScan, false, device.AdjustScan)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// CardCheck 水卡校验。
func (e *Core) CardCheck(reqJSON string) string {
	return e.simpleDevice(reqJSON, device.PathCardCheck)
}

// CardBind 水卡绑定。
func (e *Core) CardBind(reqJSON string) string {
	return e.simpleDevice(reqJSON, device.PathCardBind)
}

// QueryDeviceStart 查询设备启动信息。
func (e *Core) QueryDeviceStart(reqJSON string) string {
	return e.simpleDevice(reqJSON, device.PathDeviceStart)
}

// Unlock 出水：默认水机 /goods/water/unlock。
func (e *Core) Unlock(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	e.fillUnlockDefaults(req)
	path := device.PathWaterUnlock
	if device.IsShower(req) {
		path = device.PathShowerUnlock
	}

	// 幂等：同参数（path+token+skuId+goodsId）60s 内重复调用直接返回上次结果并。
	key := e.unlockIdempotencyKey(req, path)
	if key != "" && e.st != nil {
		if raw, hit, _ := e.st.GetIdempotent(key, time.Now().Add(-60*time.Second)); hit && raw != "" {
			var prev any
			_ = json.Unmarshal([]byte(raw), &prev)
			return replyOK(map[string]any{"idempotent": true, "unlock": prev})
		}
	}

	data, cerr := e.do(req, path, true, device.AdjustUnlock)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	if key != "" && e.st != nil {
		if b, err := json.Marshal(data); err == nil {
			_ = e.st.SaveIdempotent(key, string(b))
		}
	}
	return replyOK(data)
}

// unlockIdempotencyKey 生成 unlock 幂等键。
func (e *Core) unlockIdempotencyKey(req map[string]any, path string) string {
	e.mu.RLock()
	token := e.token
	e.mu.RUnlock()
	sku := toString(req["skuId"])
	if token == "" || sku == "" {
		return ""
	}
	parts := []string{path, token, sku, toString(req["goodsId"]), toString(req["promotions"])}
	return strings.Join(parts, "|")
}

// GoodsDetail 商品/设备详情（/goods/normal/details）。
func (e *Core) GoodsDetail(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	data, cerr := e.do(req, device.PathGoodsDetails, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	e.cacheGoods(data)
	return replyOK(data)
}

// PayChannels 后付可用支付渠道（/payChannelRoute/afterPay）。
func (e *Core) PayChannels(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	e.fillPayChannelDefaults(req)
	data, cerr := e.do(req, device.PathPayChannelAfter, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// OrderRiskCheck 风控位置预检（/orderRisk/isCheckLocation）
func (e *Core) OrderRiskCheck(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	e.fillRiskCheckDefaults(req)
	data, cerr := e.do(req, device.PathOrderRiskCheck, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// MsgSync 出水解锁结果轮询（/machine/msg/sync）。
func (e *Core) MsgSync(reqJSON string) string {
	return e.simpleDevice(reqJSON, device.PathMsgSync)
}

// BLEUnlock 蓝牙出水：默认 /goods/ble/water/unlock。
func (e *Core) BLEUnlock(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	path := device.PathBLEWaterUnlock
	if device.IsShower(req) {
		path = device.PathBLEShowerUnlock
	}
	data, cerr := e.do(req, path, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}

// WaterSync 用量同步。
func (e *Core) WaterSync(reqJSON string) string {
	return e.simpleDevice(reqJSON, device.PathWaterSync)
}

// WaterEnd 结束用水。
func (e *Core) WaterEnd(reqJSON string) string {
	return e.simpleDevice(reqJSON, device.PathWaterEnd)
}

// simpleDevice 处理「固定路径 + 纯透传」的设备类接口。
func (e *Core) simpleDevice(reqJSON, defPath string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	e.ensureHome()
	data, cerr := e.do(req, defPath, false, device.AdjustNoop)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}
