package sqlite

import (
	"database/sql"
	"encoding/json"

	"history-mirror-officer-go/internal/domain"
)

// TarotHistoryRepo 管理 tarot_readings 表。
type TarotHistoryRepo struct {
	db          *DB
	maxReadings int
}

func NewTarotHistoryRepo(db *DB) *TarotHistoryRepo {
	if db == nil {
		db = Default
	}
	return &TarotHistoryRepo{
		db:          db,
		maxReadings: 20,
	}
}

func (r *TarotHistoryRepo) SaveReading(userID, question string, cards []map[string]interface{}, interpretation string) error {
	raw, err := json.Marshal(cards)
	if err != nil {
		return err
	}
	if _, err := r.db.Exec(
		"INSERT INTO tarot_readings (user_id, question, cards, interpretation) VALUES (?, ?, ?, ?)",
		userID, question, string(raw), interpretation,
	); err != nil {
		return err
	}

	var cutoffID int64
	err = r.db.QueryRow(
		"SELECT id FROM tarot_readings WHERE user_id = ? ORDER BY id DESC LIMIT 1 OFFSET ?",
		userID, r.maxReadings,
	).Scan(&cutoffID)
	if err == nil {
		_, err = r.db.Exec("DELETE FROM tarot_readings WHERE user_id = ? AND id <= ?", userID, cutoffID)
		return err
	}
	if err == sql.ErrNoRows {
		return nil
	}
	return err
}

func (r *TarotHistoryRepo) GetRecentReadings(userID string, limit int) ([]domain.TarotReading, error) {
	if limit <= 0 {
		limit = 5
	}
	rows, err := r.db.Query(
		`SELECT question, cards, interpretation, created_at
		 FROM tarot_readings
		 WHERE user_id = ?
		 ORDER BY id DESC
		 LIMIT ?`,
		userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.TarotReading, 0, limit)
	for rows.Next() {
		var item domain.TarotReading
		var cardsRaw string
		if err := rows.Scan(&item.Question, &cardsRaw, &item.Interpretation, &item.Timestamp); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(cardsRaw), &item.Cards)
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// 倒序改为时间正序
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

func (r *TarotHistoryRepo) DeleteByUser(userID string) error {
	_, err := r.db.Exec("DELETE FROM tarot_readings WHERE user_id = ?", userID)
	return err
}
