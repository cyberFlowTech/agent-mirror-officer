package quota

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"history-mirror-officer-go/internal/config"
	"history-mirror-officer-go/internal/domain"
	"history-mirror-officer-go/internal/repository/sqlite"
	"history-mirror-officer-go/internal/services/payment"
)

// featureConfig 描述一个功能的免费额度和单价。
type featureConfig struct {
	freeLimit  int
	price      float64
	usageField string // daily_usage 表中的列名，空字符串表示不计数
}

// Manager 统一管理配额检查和扣费。
type Manager struct {
	cfg      *config.Config
	features map[string]featureConfig
}

func NewManager(cfg *config.Config) *Manager {
	return &Manager{
		cfg: cfg,
		features: map[string]featureConfig{
			"tarot_reading": {freeLimit: cfg.FreeTarotDaily, price: cfg.PriceTarotReading, usageField: "tarot_count"},
			"tarot_detail":  {freeLimit: 0, price: cfg.PriceTarotDetail, usageField: ""},
			"ai_chat":       {freeLimit: cfg.FreeChatDaily, price: cfg.PriceAIChat, usageField: "chat_count"},
		},
	}
}

// CheckAndDeduct 检查配额并扣费（如果需要）。
// 流程：免费额度优先 → 余额扣费 → 余额不足拒绝。
func (m *Manager) CheckAndDeduct(feature, userID string) (*domain.QuotaResult, error) {
	fc, ok := m.features[feature]
	if !ok {
		log.Printf("⚠️ 未知功能: %s，默认允许", feature)
		return &domain.QuotaResult{Allowed: true, IsFree: true, RemainingFree: -1}, nil
	}

	pm := payment.NewManager()
	today := time.Now().Format("2006-01-02")

	usedCount := 0
	if fc.usageField != "" {
		usedCount = m.getDailyUsage(userID, today, fc.usageField)
	}

	// 免费额度内
	if fc.freeLimit > 0 && usedCount < fc.freeLimit {
		if fc.usageField != "" {
			m.incrementUsage(userID, today, fc.usageField)
		}
		remaining := fc.freeLimit - usedCount - 1
		balance, _ := pm.GetBalance(userID)
		log.Printf("🆓 免费使用 | 用户: %s | 功能: %s | 剩余: %d", userID, feature, remaining)
		return &domain.QuotaResult{
			Allowed: true, IsFree: true, Cost: 0,
			RemainingFree: remaining, Balance: balance,
		}, nil
	}

	// 超出免费额度 → 扣费
	balance, err := pm.GetBalance(userID)
	if err != nil {
		return nil, err
	}

	if balance < fc.price {
		msg := m.buildInsufficientMessage(feature, fc.price, balance, fc.freeLimit)
		log.Printf("🚫 配额不足 | 用户: %s | 功能: %s | 需要: %.4f | 余额: %.4f", userID, feature, fc.price, balance)
		return &domain.QuotaResult{
			Allowed: false, IsFree: false, Cost: fc.price,
			RemainingFree: 0, Balance: balance, Message: msg,
		}, nil
	}

	if err := pm.DeductBalance(userID, fc.price, feature); err != nil {
		return &domain.QuotaResult{
			Allowed: false, IsFree: false, Cost: fc.price,
			Balance: balance, Message: "抱歉，刚才出了点小状况，你再试一次好吗？",
		}, nil
	}

	if fc.usageField != "" {
		m.incrementUsage(userID, today, fc.usageField)
	}

	newBalance, _ := pm.GetBalance(userID)
	log.Printf("💳 付费使用 | 用户: %s | 功能: %s | 扣费: %.4f | 余额: %.4f", userID, feature, fc.price, newBalance)
	return &domain.QuotaResult{
		Allowed: true, IsFree: false, Cost: fc.price,
		RemainingFree: 0, Balance: newBalance,
	}, nil
}

// CheckOnly 只检查配额，不扣费。
func (m *Manager) CheckOnly(feature, userID string) (*domain.QuotaResult, error) {
	fc, ok := m.features[feature]
	if !ok {
		return &domain.QuotaResult{Allowed: true, IsFree: true, RemainingFree: -1}, nil
	}

	pm := payment.NewManager()
	today := time.Now().Format("2006-01-02")

	usedCount := 0
	if fc.usageField != "" {
		usedCount = m.getDailyUsage(userID, today, fc.usageField)
	}

	balance, _ := pm.GetBalance(userID)

	if fc.freeLimit > 0 && usedCount < fc.freeLimit {
		return &domain.QuotaResult{
			Allowed: true, IsFree: true,
			RemainingFree: fc.freeLimit - usedCount, Balance: balance,
		}, nil
	}

	if balance >= fc.price {
		return &domain.QuotaResult{
			Allowed: true, IsFree: false, Cost: fc.price, Balance: balance,
		}, nil
	}

	msg := m.buildInsufficientMessage(feature, fc.price, balance, fc.freeLimit)
	return &domain.QuotaResult{
		Allowed: false, IsFree: false, Cost: fc.price, Balance: balance, Message: msg,
	}, nil
}

// GetDailySummary 返回用户今日用量摘要。
func (m *Manager) GetDailySummary(userID string) (map[string]interface{}, error) {
	today := time.Now().Format("2006-01-02")
	db := sqlite.GetDB()

	var tarotUsed, chatUsed int
	err := db.QueryRow(
		"SELECT COALESCE(tarot_count,0), COALESCE(chat_count,0) FROM daily_usage WHERE user_id = ? AND usage_date = ?",
		userID, today,
	).Scan(&tarotUsed, &chatUsed)
	if err == sql.ErrNoRows {
		tarotUsed, chatUsed = 0, 0
	} else if err != nil {
		return nil, err
	}

	pm := payment.NewManager()
	balance, _ := pm.GetBalance(userID)

	tarotFreeRemaining := m.cfg.FreeTarotDaily - tarotUsed
	if tarotFreeRemaining < 0 {
		tarotFreeRemaining = 0
	}
	chatFreeRemaining := m.cfg.FreeChatDaily - chatUsed
	if chatFreeRemaining < 0 {
		chatFreeRemaining = 0
	}

	return map[string]interface{}{
		"tarot_used":           tarotUsed,
		"tarot_free_remaining": tarotFreeRemaining,
		"tarot_free_limit":     m.cfg.FreeTarotDaily,
		"chat_used":            chatUsed,
		"chat_free_remaining":  chatFreeRemaining,
		"chat_free_limit":      m.cfg.FreeChatDaily,
		"balance":              balance,
	}, nil
}

// ---------- 内部方法 ----------

func (m *Manager) getDailyUsage(userID, today, field string) int {
	var count int
	// field 是内部可控的列名，不会有注入风险
	query := fmt.Sprintf("SELECT %s FROM daily_usage WHERE user_id = ? AND usage_date = ?", field)
	err := sqlite.GetDB().QueryRow(query, userID, today).Scan(&count)
	if err != nil {
		return 0
	}
	return count
}

func (m *Manager) incrementUsage(userID, today, field string) {
	query := fmt.Sprintf(
		`INSERT INTO daily_usage (user_id, usage_date, %s) VALUES (?, ?, 1)
		 ON CONFLICT(user_id, usage_date) DO UPDATE SET %s = %s + 1`,
		field, field, field,
	)
	if _, err := sqlite.GetDB().Exec(query, userID, today); err != nil {
		log.Printf("⚠️ 更新用量失败: %v", err)
	}
}

func (m *Manager) buildInsufficientMessage(feature string, price, balance float64, freeLimit int) string {
	names := map[string]string{
		"tarot_reading": "占卜",
		"tarot_detail":  "深度解读",
		"ai_chat":       "历史镜像分析",
	}
	name := names[feature]
	if name == "" {
		name = feature
	}

	var msg string
	if feature == "ai_chat" {
		msg = fmt.Sprintf("今天免费分析次数已经用完啦~\n\n如果你还想继续判断，单次仅需 %.2f USDT。\n\n", price)
	} else if freeLimit > 0 {
		msg = fmt.Sprintf("今天%s的机会用完了~\n\n想继续的话，充一点就好，一次只要 %.2f USDT ☕\n\n", name, price)
	} else {
		msg = fmt.Sprintf("%s需要 %.2f USDT~\n\n", name, price)
	}

	if balance > 0 {
		msg += fmt.Sprintf("你还有 %.4f USDT，差一点点就够了。\n\n", balance)
	}
	msg += "点下面按钮即可继续。"
	return msg
}
