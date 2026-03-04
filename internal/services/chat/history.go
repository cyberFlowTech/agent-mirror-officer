package chat

import (
	"database/sql"
	"log"

	"history-mirror-officer-go/internal/repository/sqlite"
)

const maxMessagesPerUser = 40

// HistoryManager 管理用户的短期对话历史（持久化到 SQLite）。
type HistoryManager struct{}

func NewHistoryManager() *HistoryManager {
	return &HistoryManager{}
}

func (m *HistoryManager) AddMessage(userID, role, content string) error {
	db := sqlite.GetDB()
	if _, err := db.Exec(
		"INSERT INTO chat_history (user_id, role, content) VALUES (?, ?, ?)",
		userID, role, content,
	); err != nil {
		return err
	}

	// 保留最近 N 条：先查第 N 条的 id，再删除更早的
	var cutoffID int64
	err := db.QueryRow(
		"SELECT id FROM chat_history WHERE user_id = ? ORDER BY id DESC LIMIT 1 OFFSET ?",
		userID, maxMessagesPerUser,
	).Scan(&cutoffID)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM chat_history WHERE user_id = ? AND id <= ?", userID, cutoffID)
	return err
}

func (m *HistoryManager) GetHistory(userID string, limit int) ([]map[string]string, error) {
	db := sqlite.GetDB()
	if limit <= 0 {
		limit = maxMessagesPerUser
	}
	rows, err := db.Query(
		"SELECT role, content FROM chat_history WHERE user_id = ? ORDER BY id DESC LIMIT ?",
		userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []map[string]string
	for rows.Next() {
		var role, content string
		if err := rows.Scan(&role, &content); err != nil {
			return nil, err
		}
		items = append(items, map[string]string{"role": role, "content": content})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 逆序改为正序（最旧在前）
	for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
		items[i], items[j] = items[j], items[i]
	}
	return items, nil
}

func (m *HistoryManager) ClearHistory(userID string) error {
	_, err := sqlite.GetDB().Exec("DELETE FROM chat_history WHERE user_id = ?", userID)
	if err == nil {
		log.Printf("🗑️ 对话历史已清除 | 用户: %s", userID)
	}
	return err
}

func (m *HistoryManager) GetMessageCount(userID string) (int, error) {
	var count int
	err := sqlite.GetDB().QueryRow(
		"SELECT COUNT(*) FROM chat_history WHERE user_id = ?", userID,
	).Scan(&count)
	return count, err
}
