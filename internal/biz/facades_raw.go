package biz

// Raw 透传一次签名请求（调试/兜底）。
func (e *Core) Raw(reqJSON string) string {
	req, err := parseObject(reqJSON)
	if err != nil {
		return replyErr("BAD_REQ", err.Error())
	}
	if !e.isReady() {
		return replyNoInit()
	}
	if toString(req["path"]) == "" {
		return replyErr("BAD_REQ", "Raw 需要 path")
	}
	data, cerr := e.do(req, "", boolVal(req["risk"]), nil)
	if cerr != nil {
		return replyFromErr(cerr)
	}
	return replyOK(data)
}
