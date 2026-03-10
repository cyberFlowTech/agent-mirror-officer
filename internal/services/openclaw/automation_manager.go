package openclaw

import "time"

// PostJob 描述自动发帖任务的最小结构，后续可映射到 sqlite 表。
type PostJob struct {
	ID          int64
	AccountID   int64
	GroupID     string
	Title       string
	Content     string
	Status      string
	ScheduledAt time.Time
	CreatedAt   time.Time
}

// AutomationManager 预留自动发帖编排入口。
type AutomationManager struct{}

func NewAutomationManager() *AutomationManager {
	return &AutomationManager{}
}

