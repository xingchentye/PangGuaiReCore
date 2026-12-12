package promo

import "strings"

// TaskItem 是 task/list 单条任务映射后的稳定对外结构。
type TaskItem struct {
	TaskCode        string `json:"taskCode"`
	Name            string `json:"name,omitempty"`
	AwardType       string `json:"awardType,omitempty"`
	AwardNumber     string `json:"awardNumber,omitempty"`
	CompletedStatus string `json:"completedStatus,omitempty"`
	DailyTaskLimit  string `json:"dailyTaskLimit,omitempty"`
	JumpLink        string `json:"jumpLink,omitempty"`
	IsVideo         bool   `json:"isVideo"`
}

// TaskItems 从 task/list 的 data 中取出任务数组（兼容 {"items":[...]}）。
func TaskItems(data any) []map[string]any {
	if m, ok := data.(map[string]any); ok {
		for _, k := range []string{"items", "rows", "list", "records", "taskList"} {
			if arr, ok := m[k].([]any); ok {
				return toTaskMaps(arr)
			}
		}
		return nil
	}
	if arr, ok := data.([]any); ok {
		return toTaskMaps(arr)
	}
	return nil
}

// toTaskMaps 过滤出数组中的对象元素。
func toTaskMaps(arr []any) []map[string]any {
	out := make([]map[string]any, 0, len(arr))
	for _, it := range arr {
		if m, ok := it.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

// MapTaskItem 把单条原始任务映射为 TaskItem（字段名兼容官方多种拼写）。
func MapTaskItem(m map[string]any) TaskItem {
	name := firstStr(m, "name", "title", "taskTitle", "taskName")
	return TaskItem{
		TaskCode:        firstStr(m, "taskCode", "taskId", "code"),
		Name:            name,
		AwardType:       firstStr(m, "awardType"),
		AwardNumber:     firstStr(m, "awardNumber", "awardAmount"),
		CompletedStatus: firstStr(m, "completedStatus", "completeStatus", "status"),
		DailyTaskLimit:  firstStr(m, "dailyTaskLimit", "dayLimit", "dailyLimit"),
		JumpLink:        firstStr(m, "jumpLink", "jumpUrl", "link", "url"),
		IsVideo:         IsVideoTaskName(name),
	}
}

// MapTaskItems 批量映射。
func MapTaskItems(items []map[string]any) []TaskItem {
	out := make([]TaskItem, 0, len(items))
	for _, m := range items {
		out = append(out, MapTaskItem(m))
	}
	return out
}

// IsVideoTaskName 判断任务名是否「看视频 / 看广告」类（用于 isVideo 标记）。
func IsVideoTaskName(name string) bool {
	return strings.Contains(name, "看视频") || strings.Contains(name, "看广告")
}

// CouponPreferential 从可用券原始对象里尽力取抵扣金额（preferentialAm）
func CouponPreferential(raw map[string]any) float64 {
	if raw == nil {
		return 0
	}
	for _, k := range []string{"preferentialAmount", "discountAmount", "reduce", "amount"} {
		if v, ok := raw[k]; ok {
			if f := toFloat(v); f > 0 {
				return f
			}
		}
	}
	return 0
}

// firstStr 返回第一个非空字符串字段。
func firstStr(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			if s := looseStr(v); s != "" {
				return s
			}
		}
	}
	return ""
}
