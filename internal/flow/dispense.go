package flow

import (
	"context"
	"net/url"

	sdkdevice "github.com/xingchentye/PangGuaiReCore/internal/device"
	"github.com/xingchentye/PangGuaiReCore/internal/protocol"
	"github.com/xingchentye/PangGuaiReCore/internal/service/device"
)

// reservedKeys 是不进入表单的保留控制键（与 biz.buildForm 保持一致）。
var reservedKeys = map[string]bool{"path": true, "method": true, "headers": true, "risk": true, "form": true}

// buildFormLocal 把 map 请求里非保留的标量键转换为表单；支持嵌套 "form" 子表。
func buildFormLocal(req map[string]any) url.Values {
	form := url.Values{}
	for k, v := range req {
		if reservedKeys[k] {
			continue
		}
		switch v.(type) {
		case map[string]any, []any:
			continue
		}
		if s := toString(v); s != "" {
			form.Set(k, s)
		}
	}
	if fm, ok := req["form"].(map[string]any); ok {
		for k, v := range fm {
			form.Set(k, toString(v))
		}
	}
	return form
}

// ScanFlow 扫码编排：归一化 SN 后调用 /goods/scan/v2，返回设备/商品信息。
func (f *Flows) ScanFlow(ctx context.Context, req map[string]any) (any, error) {
	dev := device.New(f.C)
	form := buildFormLocal(req)
	sdkdevice.AdjustScan(req, form)
	return dev.Scan(ctx, form)
}

// DispenseResult 是一次取水编排的结果。
type DispenseResult struct {
	Scan    any `json:"scan"`
	Details any `json:"details,omitempty"`
	Unlock  any `json:"unlock"`
	Sync    any `json:"sync,omitempty"`
	End     any `json:"end,omitempty"`
}

// DispenseFlow 串起「扫码 → 详情 → 解锁 → 同步 → 结束」的完整取水链路。
func (f *Flows) DispenseFlow(ctx context.Context, req map[string]any) (*DispenseResult, error) {
	dev := device.New(f.C)

	scanData, err := f.ScanFlow(ctx, req)
	if err != nil {
		return nil, err
	}
	result := &DispenseResult{Scan: scanData}

	goodsID := toString(req["goodsId"])
	if goodsID == "" {
		if m, ok := scanData.(map[string]any); ok {
			goodsID = toString(m["goodsId"])
		}
	}
	if goodsID == "" {
		goodsID = f.C.Goods().GoodsID
	}
	if goodsID != "" {
		details, derr := dev.GoodsDetail(ctx, protocol.GoodsDetailReq{GoodsID: goodsID})
		if derr != nil {
			return nil, derr
		}
		result.Details = details
	}

	skuID := toString(req["skuId"])
	unlock, uerr := dev.Unlock(ctx, protocol.WaterUnlockReq{
		SkuID:  skuID,
		Shower: sdkdevice.IsShower(req),
	})
	if uerr != nil {
		return nil, uerr
	}
	result.Unlock = unlock

	if boolVal(req["autoEnd"]) && skuID != "" && goodsID != "" {
		if syncData, serr := dev.WaterSync(ctx, protocol.WaterSyncReq{SkuID: skuID}); serr == nil {
			result.Sync = syncData
		}
		if endData, eerr := dev.WaterEnd(ctx, protocol.WaterEndReq{GoodsID: goodsID}); eerr == nil {
			result.End = endData
		}
	}
	return result, nil
}
