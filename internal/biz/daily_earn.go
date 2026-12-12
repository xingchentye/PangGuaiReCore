// Package biz：每日自动做「可自证/客户端能完成」的积分或券任务。
package biz

import (
	"context"
)

// DailyEarn 每日自动攒积分/券。
func (e *Core) DailyEarn(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	force := boolVal(req["force"])
	summary, ferr := e.flows.DailyEarnFlow(context.Background(), force)
	if ferr != nil {
		return replyFromError(ferr)
	}
	return replyOK(summary)
}
