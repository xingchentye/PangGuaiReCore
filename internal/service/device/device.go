// Package device 提供设备/出水域的强类型服务：扫码、详情、解锁、同步、结束、水卡、蓝牙等。
package device

import (
	"context"
	"net/http"
	"net/url"

	sdkdevice "github.com/xingchentye/PangGuaiReCore/internal/device"
	"github.com/xingchentye/PangGuaiReCore/internal/protocol"
	"github.com/xingchentye/PangGuaiReCore/internal/service"
)

// Service 是设备域服务。
type Service struct{ c service.Client }

// New 构造设备域服务。
func New(c service.Client) *Service { return &Service{c: c} }

// Scan 扫码（/goods/scan/v2）。
func (s *Service) Scan(ctx context.Context, form url.Values) (any, error) {
	if err := s.c.Home(ctx); err != nil {
		return nil, err
	}
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathScan, form, nil, false)
}

// GoodsDetail 商品/设备详情，成功后刷新缓存。
func (s *Service) GoodsDetail(ctx context.Context, req protocol.GoodsDetailReq) (any, error) {
	if err := s.c.Home(ctx); err != nil {
		return nil, err
	}
	data, err := s.c.DoJSON(ctx, http.MethodPost, protocol.PathGoodsDetails, req.ToForm(), nil, false)
	if err != nil {
		return nil, err
	}
	s.c.CacheGoods(data)
	return data, nil
}

// Unlock 出水解锁（水/淋浴），携带风控头。
func (s *Service) Unlock(ctx context.Context, req protocol.WaterUnlockReq) (any, error) {
	if err := s.c.Home(ctx); err != nil {
		return nil, err
	}
	gc := s.c.Goods()
	cfg := s.c.Config()

	// 复用 sdkdevice.AdjustUnlock 的归一化/默认促销逻辑，确保表单与抓包逐字节一致。
	m := map[string]any{"skuId": req.SkuID, "promotions": req.Promotions}
	for k, vs := range req.Extra {
		if len(vs) > 0 {
			if _, exists := m[k]; !exists {
				m[k] = vs[0]
			}
		}
	}
	form := url.Values{}
	sdkdevice.AdjustUnlock(m, form)
	// 补回可选营销透传字段（AdjustUnlock 只保留 skuId+promotions）。
	for _, k := range []string{"marketingList", "marketingId", "preferentialAmount"} {
		if v := req.Extra.Get(k); v != "" {
			form.Set(k, v)
		}
	}

	headers := map[string]string{
		"imei":         service.FirstNonEmpty(req.Extra.Get("imei"), gc.Imei),
		"categoryCode": service.FirstNonEmpty(req.Extra.Get("categoryCode"), gc.CategoryCode),
		"lat":          service.FirstNonEmpty(req.Extra.Get("lat"), cfg.Lat),
		"lng":          service.FirstNonEmpty(req.Extra.Get("lng"), cfg.Lng),
	}
	path := protocol.PathWaterUnlock
	if req.Shower {
		path = protocol.PathShowerUnlock
	}
	return s.c.DoJSON(ctx, http.MethodPost, path, form, headers, true)
}

// WaterSync 出水同步（/goods/water/sync）。
func (s *Service) WaterSync(ctx context.Context, req protocol.WaterSyncReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathWaterSync, req.ToForm(), nil, false)
}

// WaterEnd 结束用水（/goods/endWater）。
func (s *Service) WaterEnd(ctx context.Context, req protocol.WaterEndReq) (any, error) {
	return s.c.DoJSON(ctx, http.MethodPost, protocol.PathWaterEnd, req.ToForm(), nil, false)
}

// BLEUnlock 蓝牙出水解锁。
func (s *Service) BLEUnlock(ctx context.Context, form url.Values, shower bool) (any, error) {
	if err := s.c.Home(ctx); err != nil {
		return nil, err
	}
	path := protocol.PathBLEWaterUnlock
	if shower {
		path = protocol.PathBLEShowerUnlock
	}
	return s.c.DoJSON(ctx, http.MethodPost, path, form, nil, false)
}

// Simple 是通用设备端点透传（水卡校验/绑定、设备启动、消息同步等）。
func (s *Service) Simple(ctx context.Context, path string, form url.Values) (any, error) {
	if err := s.c.Home(ctx); err != nil {
		return nil, err
	}
	return s.c.DoJSON(ctx, http.MethodPost, path, form, nil, false)
}
