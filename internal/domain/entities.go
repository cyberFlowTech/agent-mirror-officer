package domain

import "time"

type UserMemory struct {
	UserID            string
	UserName          string
	MemoryData        map[string]interface{}
	ConversationCount int
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type ConversationBufferMsg struct {
	ID        int64
	UserID    string
	Role      string
	Content   string
	CreatedAt time.Time
}

type ExtractionLog struct {
	UserID          string
	LastExtraction  time.Time
	ExtractionCount int
}

type TarotCardResult struct {
	Position string `json:"position"`
	Card     string `json:"card"`
	Meaning  string `json:"meaning"`
}

type GroupFortune struct {
	GroupID     string
	FortuneDate string
	FortuneData map[string]interface{}
	CreatedAt   time.Time
}

type GroupRanking struct {
	ID            int64
	GroupID       string
	UserID        string
	UserName      string
	PositiveCount int
	Cards         []string
	RankingDate   string
	CreatedAt     time.Time
}

type PKRecord struct {
	ID         int64
	GroupID    string
	User1ID    string
	User1Name  string
	User1Cards []map[string]interface{}
	User1Score int
	User2ID    string
	User2Name  string
	User2Cards []map[string]interface{}
	User2Score int
	WinnerID   *string
	CreatedAt  time.Time
}

type UserBalance struct {
	UserID          string
	Balance         float64
	TotalRecharged  float64
	TotalSpent      float64
	UpdatedAt       time.Time
}

type UserWallet struct {
	UserID      string
	WalletIndex int
	Address     string
	CreatedAt   time.Time
}

type RechargeOrder struct {
	ID             int64
	UserID         string
	OrderID        string
	Amount         float64
	DepositAddress string
	Status         string
	TxHash         string
	SweepTxHash    string
	FromAddress    string
	CreatedAt      time.Time
	ConfirmedAt    *time.Time
	ExpiredAt      *time.Time
}

type SpendRecord struct {
	ID        int64
	UserID    string
	Feature   string
	Amount    float64
	CreatedAt time.Time
}

type DailyUsage struct {
	UserID     string
	UsageDate  string
	TarotCount int
	ChatCount  int
}

type ProactiveSchedule struct {
	UserID      string
	TriggerType string
	NextTrigger time.Time
	LastSent    *time.Time
	Enabled     bool
}

