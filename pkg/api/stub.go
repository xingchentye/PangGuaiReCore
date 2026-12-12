package api

// notImplemented 返回统一失败 JSON（供 v0 占位；biz 层实现后应基本不再触发）。
func notImplemented(name string) string {
	return `{"ok":false,"code":"NOT_IMPLEMENTED","msg":"` + name + ` not wired yet"}`
}
