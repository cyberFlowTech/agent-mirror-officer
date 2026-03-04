package sqlite

import (
	"database/sql"

	"history-mirror-officer-go/internal/domain"
)

// ChatHistoryRepo 管理 chat_history 表。
type ChatHistoryRepo struct {
	db          *DB
	maxMessages int
}

func NewChatHistoryRepo(db *DB) *ChatHistoryRepo {
	if db == nil {
		db = Default
	}
	return &ChatHistoryRepo{
		db:          db,
		maxMessages: 40,
	}
}

func (r *ChatHistoryRepo) AddMessage(userID, role, content string) error {
	if _, err := r.db.Exec(
		"INSERT INTO chat_history (user_id, role, content) VALUES (?, ?, ?)",
		userID, role, content,
	); err != nil {
		return err
	}

	var cutoffID int64
	err := r.db.QueryRow(
		"SELECT id FROM chat_history WHERE user_id = ? ORDER BY id DESC LIMIT 1 OFFSET ?",
		userID, r.maxMessages,
	).Scan(&cutoffID)
	if err == nil {
		_, err = r.db.Exec("DELETE FROM chat_history WHERE user_id = ? AND id <= ?", userID, cutoffID)
		return err
	}
	if err == sql.ErrNoRows {
		return nil
	}
	return err
}

func (r *ChatHistoryRepo) GetHistory(userID string, limit int) ([]domain.ChatMessage, error) {
	if limit <= 0 {
		limit = 40
	}
	rows, err := r.db.Query(
		"SELECT role, content FROM chat_history WHERE user_id = ? ORDER BY id DESC LIMIT ?",
		userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.ChatMessage, 0, limit)
	for rows.Next() {
		var m domain.ChatMessage
		if err := rows.Scan(&m.Role, &m.Content); err != nil {
			return nil, err
		}
		items = append(items, m)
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

func (r *ChatHistoryRepo) ClearHistory(userID string) error {
	_, err := r.db.Exec("DELETE FROM chat_history WHERE user_id = ?", userID)
	return err
}

func (r *ChatHistoryRepo) GetMessageCount(userID string) (int, error) {
	var count int
	err := r.db.QueryRow("SELECT COUNT(*) FROM chat_history WHERE userID = ?", userID).Scan(&count)
	return count, err
}
