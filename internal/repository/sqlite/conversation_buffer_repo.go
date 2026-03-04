package sqlite

import (
	"database/sql"
	"time"

	"history-mirror-officer-go/internal/domain"
)

// ConversationBufferRepo 管理 conversation_buffer + extraction_log 表。
type ConversationBufferRepo struct {
	db *DB
}

func NewConversationBufferRepo(db *DB) *ConversationBufferRepo {
	if db == nil {
		db = Default
	}
	return &ConversationBufferRepo{db: db}
}

func (r *ConversationBufferRepo) AddMessage(userID, role, content string) error {
	_, err := r.db.Exec(
		"INSERT INTO conversation_buffer (user_id, role, content) VALUES (?, ?, ?)",
		userID, role, content,
	)
	return err
}

func (r *ConversationBufferRepo) Count(userID string) (int, error) {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM conversation_buffer WHERE user_id = ?",
		userID,
	).Scan(&count)
	return count, err
}

func (r *ConversationBufferRepo) LastExtraction(userID string) (time.Time, bool, error) {
	var ts string
	err := r.db.QueryRow(
		"SELECT last_extraction FROM extraction_log WHERE user_id = ?",
		userID,
	).Scan(&ts)
	if err == sql.ErrNoRows {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	if ts == "" {
		return time.Time{}, false, nil
	}
	t, err := time.Parse("2006-01-02 15:04:05", ts)
	if err != nil {
		return time.Time{}, false, nil
	}
	return t, true, nil
}

// FetchAndClear 原子地读取并清空用户缓冲区，同时更新 extraction_log。
func (r *ConversationBufferRepo) FetchAndClear(userID string) ([]domain.BufferMessage, error) {
	var out []domain.BufferMessage
	now := time.Now().Format("2006-01-02 15:04:05")
	err := r.db.WithTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(
			`SELECT role, content, created_at
			 FROM conversation_buffer
			 WHERE user_id = ?
			 ORDER BY id ASC`,
			userID,
		)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var item domain.BufferMessage
			if err := rows.Scan(&item.Role, &item.Content, &item.Timestamp); err != nil {
				return err
			}
			out = append(out, item)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if len(out) == 0 {
			return nil
		}

		if _, err := tx.Exec("DELETE FROM conversation_buffer WHERE user_id = ?", userID); err != nil {
			return err
		}
		if _, err := tx.Exec(
			`INSERT INTO extraction_log (user_id, last_extraction, extraction_count)
			 VALUES (?, ?, 1)
			 ON CONFLICT(user_id) DO UPDATE SET
			   last_extraction = excluded.last_extraction,
			   extraction_count = extraction_count + 1`,
			userID, now,
		); err != nil {
			return err
		}
		return nil
	})
	return out, err
}

func (r *ConversationBufferRepo) Clear(userID string) error {
	_, err := r.db.Exec("DELETE FROM conversation_buffer WHERE user_id = ?", userID)
	return err
}
