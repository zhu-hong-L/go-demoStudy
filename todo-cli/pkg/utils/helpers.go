package utils

import (
	"fmt"
	"time"
)

//ParseDate 解析日期字符串
func ParseDate(dateStr string) (time.Time, error) {
	if dateStr == "" {

		return time.Time{}, nil

	}
	layouts := []string{
		"2006-01-02",
		"2006/01/02",
		"2006-01-02 15:04",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, dateStr); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("无效的日期格式:%s", dateStr)
}

//FormatDate 格式化日期
func FormatDate(t time.Time) string {
	if t.IsZero() {
		return "无"
	}
	return t.Format("2006-01-02")
}

//解析任务Id工具函数
func ParseTaskId(idStr string) (int, error) {
	var id int
	if _,err := fmt.Sscanf(idStr, "%d", &id); err != nil {
		return 0, fmt.Errorf("无效的任务Id:%s", idStr)
	}
	return id, nil
}