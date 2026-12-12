// Command pagui-cli 是主机侧联调 CLI：直接调用 pkg/api 稳定门面。
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/xingchentye/PangGuaiReCore/pkg/api"
)

// globalFlags 汇集所有全局 flag 的解析结果指针。
type globalFlags struct {
	config string
	imei   string
	cat    string
	lat    string
	lng    string
}

// headerMap 依据全局 flag 构造请求头映射（只放用户实际提供的字段）。
func (g *globalFlags) headerMap() map[string]string {
	h := map[string]string{}
	if g.imei != "" {
		h["imei"] = g.imei
	}
	if g.cat != "" {
		h["categoryCode"] = g.cat
	}
	if g.lat != "" {
		h["lat"] = g.lat
	}
	if g.lng != "" {
		h["lng"] = g.lng
	}
	return h
}

// attachHeaders 在 reqJSON 上挂 "_headers"（仅当至少给了一个头字段）。
func (g *globalFlags) attachHeaders(req map[string]any) {
	if h := g.headerMap(); len(h) > 0 {
		req["_headers"] = h
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `pagui-cli -config cfg.json <cmd> [args...]

子命令：
  sms <phone>                                       发送短信验证码 (SMSLoginStart)
  login <phone> <code>                              短信登录 (SMSLogin)
  scan <qr> [lat lng]                               扫码解析 (Scan)
  devstart <orderNo>                                查询设备启动信息 (QueryDeviceStart)
  unlock <goodsId> <skuId> [payType] [promotions] [iotBOrderNo]
                                                    出水 (Unlock，自动带风控头/risk)
  sync <skuId>                                      用量同步 (WaterSync)
  end <goodsId>                                     结束用水 (WaterEnd)
  afterpay <orderNo>                                支付回查 (AfterPay)
  trade '<form json>'                               下单 (TradeCreate，自动带风控头/risk)
  raw '<json>'                                      透传签名请求 (Raw)
  version                                           内核版本 (Version)

全局 flags：
  -config <path>   配置 JSON 文件路径（原文传给 api.Init）
  -imei <imei>     请求头 imei
  -cat <cc>        请求头 categoryCode
  -lat <lat>       请求头 lat
  -lng <lng>       请求头 lng
`)
}

// mustJSON 序列化，失败即退出（属程序错误而非业务失败）。
func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		fmt.Fprintf(os.Stderr, "marshal reqJSON: %v\n", err)
		os.Exit(2)
	}
	return string(b)
}

// argOrEmpty 越界保护取参。
func argOrEmpty(args []string, i int) string {
	if i < len(args) {
		return args[i]
	}
	return ""
}

// parseOK 判断返回 JSON 是否可解析且 ok==true。
func parseOK(s string) bool {
	var r struct {
		Ok bool `json:"ok"`
	}
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		return false
	}
	return r.Ok
}

func main() {
	var g globalFlags
	flag.StringVar(&g.config, "config", "", "配置 JSON 文件路径")
	flag.StringVar(&g.imei, "imei", "", "请求头 imei")
	flag.StringVar(&g.cat, "cat", "", "请求头 categoryCode")
	flag.StringVar(&g.lat, "lat", "", "请求头 lat")
	flag.StringVar(&g.lng, "lng", "", "请求头 lng")
	flag.Usage = usage
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	cmd, rest := args[0], args[1:]

	// 读取 cfg.json 原文（缺失时传空串，仍调用 Init）。
	cfgJSON := ""
	if g.config != "" {
		b, err := os.ReadFile(g.config)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read config %q: %v\n", g.config, err)
			os.Exit(2)
		}
		cfgJSON = string(b)
	}

	// 启动初始化：打印返回值到 stderr，保持 stdout 只有子命令结果 JSON。
	if initRes := api.Init(cfgJSON); initRes != "" {
		fmt.Fprintln(os.Stderr, initRes)
	}

	var result string
	switch cmd {
	case "sms":
		result = api.SMSLoginStart(mustJSON(map[string]any{"phone": argOrEmpty(rest, 0)}))

	case "login":
		result = api.SMSLogin(mustJSON(map[string]any{
			"phone": argOrEmpty(rest, 0),
			"code":  argOrEmpty(rest, 1),
		}))

	case "scan":
		req := map[string]any{"qr": argOrEmpty(rest, 0)}
		if len(rest) >= 3 {
			req["lat"] = rest[1]
			req["lng"] = rest[2]
		}
		result = api.Scan(mustJSON(req))

	case "devstart":
		result = api.QueryDeviceStart(mustJSON(map[string]any{"orderNo": argOrEmpty(rest, 0)}))

	case "unlock":
		req := map[string]any{
			"goodsId": argOrEmpty(rest, 0),
			"skuId":   argOrEmpty(rest, 1),
		}
		if v := argOrEmpty(rest, 2); v != "" {
			req["payType"] = v
		}
		if v := argOrEmpty(rest, 3); v != "" {
			req["promotions"] = v
		}
		if v := argOrEmpty(rest, 4); v != "" {
			req["iotBOrderNo"] = v
		}
		g.attachHeaders(req)
		req["risk"] = true
		result = api.Unlock(mustJSON(req))

	case "sync":
		result = api.WaterSync(mustJSON(map[string]any{"skuId": argOrEmpty(rest, 0)}))

	case "end":
		result = api.WaterEnd(mustJSON(map[string]any{"goodsId": argOrEmpty(rest, 0)}))

	case "afterpay":
		result = api.AfterPay(mustJSON(map[string]any{"orderNo": argOrEmpty(rest, 0)}))

	case "trade":
		var form map[string]any
		if err := json.Unmarshal([]byte(argOrEmpty(rest, 0)), &form); err != nil {
			fmt.Fprintf(os.Stderr, "trade: 解析 form JSON 失败: %v\n", err)
			os.Exit(2)
		}
		g.attachHeaders(form)
		form["risk"] = true
		result = api.TradeCreate(mustJSON(form))

	case "raw":
		raw := argOrEmpty(rest, 0)
		if len(g.headerMap()) > 0 {
			var obj map[string]any
			if err := json.Unmarshal([]byte(raw), &obj); err != nil {
				fmt.Fprintf(os.Stderr, "raw: 解析 JSON 失败: %v\n", err)
				os.Exit(2)
			}
			g.attachHeaders(obj)
			raw = mustJSON(obj)
		}
		result = api.Raw(raw)

	case "version":
		result = api.Version()

	default:
		fmt.Fprintf(os.Stderr, "未知子命令: %q\n\n", cmd)
		usage()
		os.Exit(2)
	}

	// 子命令结果原样打印到 stdout。
	fmt.Println(result)

	if parseOK(result) {
		os.Exit(0)
	}
	os.Exit(2)
}
