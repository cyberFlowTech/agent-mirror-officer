package domain

// ChatMessage 表示一条对话消息。
type ChatMessage struct {
	Role    string
	Content string
}

// BufferMessage 表示缓冲区中的对话记录。
type BufferMessage struct {
	Role      string
	Content   string
	Timestamp string
}

// TarotReading 表示一条塔罗记录。
type TarotReading struct {
	Timestamp      string
	Question       string
	Cards          []map[string]interface{}
	Interpretation string
}

// IntentResult 是自然语言意图识别结果。
type IntentResult struct {
	Intent string
	Query  string
}

// QuotaResult 是配额检查结果。
type QuotaResult struct {
	Allowed       bool
	IsFree        bool
	Cost          float64
	RemainingFree int
	Balance       float64
	Message       string
}

// DailySummary 是每日用量摘要。
type DailySummary struct {
	TarotUsed          int
	TarotFreeRemaining int
	TarotFreeLimit     int
	ChatUsed           int
	ChatFreeRemaining  int
	ChatFreeLimit      int
	Balance            float64
}
