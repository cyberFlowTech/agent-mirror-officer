package tarot

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"history-mirror-officer-go/internal/domain"
	"history-mirror-officer-go/internal/repository/sqlite"
)

const maxReadingsPerUser = 20

// HistoryManager 管理用户的塔罗占卜历史记录。
type HistoryManager struct{}

func NewHistoryManager() *HistoryManager {
	return &HistoryManager{}
}

func (m *HistoryManager) SaveReading(userID, question string, cards []domain.TarotCardResult, interpretation string) error {
	db := sqlite.GetDB()
	cardsRaw, err := json.Marshal(cards)
	if err != nil {
		return fmt.Errorf("序列化牌面失败: %w", err)
	}

	// 截断过长的解读文本
	interp := interpretation
	if len([]rune(interp)) > 1000 {
		interp = string([]rune(interp)[:1000])
	}

	if _, err := db.Exec(
		"INSERT INTO tarot_readings (user_id, question, cards, interpretation) VALUES (?, ?, ?, ?)",
		userID, question, string(cardsRaw), interp,
	); err != nil {
		return err
	}

	// 保留最近 N 条
	var cutoffID int64
	err = db.QueryRow(
		"SELECT id FROM tarot_readings WHERE user_id = ? ORDER BY id DESC LIMIT 1 OFFSET ?",
		userID, maxReadingsPerUser,
	).Scan(&cutoffID)
	if err == nil {
		_, err = db.Exec("DELETE FROM tarot_readings WHERE user_id = ? AND id <= ?", userID, cutoffID)
		return err
	}
	if err == sql.ErrNoRows {
		return nil
	}
	return err
}

func (m *HistoryManager) GetRecentReadings(userID string, limit int) ([]domain.TarotReading, error) {
	if limit <= 0 {
		limit = 5
	}
	rows, err := sqlite.GetDB().Query(
		`SELECT question, cards, interpretation, created_at
		 FROM tarot_readings WHERE user_id = ?
		 ORDER BY id DESC LIMIT ?`,
		userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.TarotReading
	for rows.Next() {
		var tr domain.TarotReading
		var cardsRaw string
		if err := rows.Scan(&tr.Question, &cardsRaw, &tr.Interpretation, &tr.Timestamp); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(cardsRaw), &tr.Cards)
		out = append(out, tr)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 逆序 → 时间正序
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

func (m *HistoryManager) GetReadingCount(userID string) (int, error) {
	var count int
	err := sqlite.GetDB().QueryRow(
		"SELECT COUNT(*) FROM tarot_readings WHERE user_id = ?", userID,
	).Scan(&count)
	return count, err
}

// FormatReadingsForAI 将塔罗历史格式化为 AI 可读文本（含人性化时间描述）。
func (m *HistoryManager) FormatReadingsForAI(readings []domain.TarotReading) string {
	if len(readings) == 0 {
		return ""
	}

	nowStr := time.Now().Format("2006-01-02 15:04")
	var sb strings.Builder
	fmt.Fprintf(&sb, "【用户的塔罗占卜历史】（当前时间: %s）\n\n", nowStr)

	for i, reading := range readings {
		relTime := humanizeTime(reading.Timestamp)
		fmt.Fprintf(&sb, "占卜 %d（%s，%s）:\n", i+1, relTime, reading.Timestamp)
		fmt.Fprintf(&sb, "问题: %s\n", reading.Question)
		sb.WriteString("牌面:\n")
		for _, card := range reading.Cards {
			pos, _ := card["position"].(string)
			name, _ := card["card"].(string)
			fmt.Fprintf(&sb, "  • %s: %s\n", pos, name)
		}
		if reading.Interpretation != "" {
			interp := reading.Interpretation
			if len([]rune(interp)) > 200 {
				interp = string([]rune(interp)[:200]) + "..."
			}
			fmt.Fprintf(&sb, "解读: %s\n\n", interp)
		}
	}

	sb.WriteString("【重要提醒】引用占卜记录时，请根据上面的相对时间自然表达：\n")
	sb.WriteString("  - 如果是「刚刚」或「几分钟前」→ 说「你刚才占的那次」「刚才的牌面」\n")
	sb.WriteString("  - 如果是「今天上午/下午」→ 说「你今天上午那次占卜」\n")
	sb.WriteString("  - 如果是「昨天」→ 说「你昨天占的」\n")
	sb.WriteString("  - 如果是「几天前」→ 说「你前几天占的」\n")
	sb.WriteString("  - 不要笼统地说「我记得你之前」「你上次」，要用具体的时间感\n")

	return sb.String()
}

// humanizeTime 将时间字符串转为人性化描述（"刚刚""昨天"等）。
func humanizeTime(ts string) string {
	t, err := time.Parse("2006-01-02 15:04:05", ts)
	if err != nil {
		t, err = time.Parse("2006-01-02 15:04", ts)
		if err != nil {
			return ts
		}
	}

	now := time.Now()
	diff := now.Sub(t)
	minutes := diff.Minutes()
	hours := diff.Hours()
	days := int(hours / 24)

	switch {
	case minutes < 5:
		return "刚刚"
	case minutes < 30:
		return fmt.Sprintf("%d分钟前", int(minutes))
	case minutes < 60:
		return "半小时前"
	case hours < 2:
		return "1小时前"
	case days == 0:
		hour := t.Hour()
		switch {
		case hour < 6:
			return "今天凌晨"
		case hour < 12:
			return "今天上午"
		case hour < 14:
			return "今天中午"
		case hour < 18:
			return "今天下午"
		default:
			return "今天晚上"
		}
	case days == 1:
		return "昨天"
	case days == 2:
		return "前天"
	case days <= 7:
		return fmt.Sprintf("%d天前", days)
	case days <= 14:
		return "大约一周前"
	case days <= 30:
		return fmt.Sprintf("大约%d周前", days/7)
	case days <= 60:
		return "大约一个月前"
	default:
		return fmt.Sprintf("大约%d个月前", days/30)
	}
}

