package memory

import (
	"database/sql"
	"log"
	"sync"
	"time"

	"history-mirror-officer-go/internal/repository/sqlite"
)

// ConversationBuffer 对话缓冲区（持久化 + 按用户独立加锁）。
// 累积一定条数或超过一定时间后触发记忆提取。
type ConversationBuffer struct {
	locks        sync.Map // user_id -> *sync.Mutex
	triggerCount int
	triggerHours int
}

func NewConversationBuffer() *ConversationBuffer {
	return &ConversationBuffer{
		triggerCount: 5,
		triggerHours: 24,
	}
}

func (b *ConversationBuffer) getLock(userID string) *sync.Mutex {
	v, _ := b.locks.LoadOrStore(userID, &sync.Mutex{})
	return v.(*sync.Mutex)
}

func (b *ConversationBuffer) AddMessage(userID, role, content string) error {
	mu := b.getLock(userID)
	mu.Lock()
	defer mu.Unlock()

	_, err := sqlite.GetDB().Exec(
		"INSERT INTO conversation_buffer (user_id, role, content) VALUES (?, ?, ?)",
		userID, role, content,
	)
	return err
}

// ShouldExtract 判断是否触发记忆提取。
// 触发条件（满足任一）：消息数 >= triggerCount，或距上次提取 >= triggerHours 且缓冲非空。
func (b *ConversationBuffer) ShouldExtract(userID string) (bool, error) {
	mu := b.getLock(userID)
	mu.Lock()
	defer mu.Unlock()

	db := sqlite.GetDB()

	var count int
	if err := db.QueryRow(
		"SELECT COUNT(*) FROM conversation_buffer WHERE user_id = ?", userID,
	).Scan(&count); err != nil {
		return false, err
	}
	if count == 0 {
		return false, nil
	}

	if count >= b.triggerCount {
		log.Printf("🔔 触发提取 | 用户: %s | 原因: 对话数 %d >= %d", userID, count, b.triggerCount)
		return true, nil
	}

	// 检查距上次提取的时间
	var lastTS string
	err := db.QueryRow(
		"SELECT last_extraction FROM extraction_log WHERE user_id = ?", userID,
	).Scan(&lastTS)
	if err == nil && lastTS != "" {
		if lastTime, parseErr := time.Parse("2006-01-02 15:04:05", lastTS); parseErr == nil {
			hours := time.Since(lastTime).Hours()
			if hours >= float64(b.triggerHours) {
				log.Printf("🔔 触发提取 | 用户: %s | 原因: 距上次已 %.1fh", userID, hours)
				return true, nil
			}
		}
	} else if err != nil && err != sql.ErrNoRows {
		return false, err
	}

	return false, nil
}

// GetAndClear 原子地读取并清空缓冲区，同时更新 extraction_log。
func (b *ConversationBuffer) GetAndClear(userID string) ([]map[string]string, error) {
	mu := b.getLock(userID)
	mu.Lock()
	defer mu.Unlock()

	db := sqlite.GetDB()
	var conversations []map[string]string

	err := db.WithTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(
			"SELECT role, content FROM conversation_buffer WHERE user_id = ? ORDER BY id ASC",
			userID,
		)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var role, content string
			if err := rows.Scan(&role, &content); err != nil {
				return err
			}
			conversations = append(conversations, map[string]string{"role": role, "content": content})
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(conversations) == 0 {
			return nil
		}

		if _, err := tx.Exec("DELETE FROM conversation_buffer WHERE user_id = ?", userID); err != nil {
			return err
		}

		now := time.Now().Format("2006-01-02 15:04:05")
		_, err = tx.Exec(
			`INSERT INTO extraction_log (user_id, last_extraction, extraction_count)
			 VALUES (?, ?, 1)
			 ON CONFLICT(user_id) DO UPDATE SET
			   last_extraction = excluded.last_extraction,
			   extraction_count = extraction_count + 1`,
			userID, now,
		)
		return err
	})

	if err != nil {
		return nil, err
	}
	if len(conversations) > 0 {
		log.Printf("🧠 取出缓冲区 | 用户: %s | 共 %d 条", userID, len(conversations))
	}
	return conversations, nil
}

func (b *ConversationBuffer) ClearBuffer(userID string) error {
	mu := b.getLock(userID)
	mu.Lock()
	defer mu.Unlock()
	_, err := sqlite.GetDB().Exec("DELETE FROM conversation_buffer WHERE user_id = ?", userID)
	return err
}
