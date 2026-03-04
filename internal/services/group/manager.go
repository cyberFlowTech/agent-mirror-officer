package group

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"history-mirror-officer-go/internal/domain"
	"history-mirror-officer-go/internal/repository/sqlite"
)

// Manager 管理群组运势、排行榜和 PK 对战数据。
type Manager struct{}

func NewManager() *Manager {
	return &Manager{}
}

func (m *Manager) GetGroupDailyFortune(groupID string) (map[string]interface{}, error) {
	today := time.Now().Format("2006-01-02")
	var raw string
	err := sqlite.GetDB().QueryRow(
		"SELECT fortune_data FROM group_fortunes WHERE group_id = ? AND fortune_date = ?",
		groupID, today,
	).Scan(&raw)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return nil, err
	}
	return result, nil
}

func (m *Manager) SetGroupDailyFortune(groupID string, fortune map[string]interface{}) error {
	today := time.Now().Format("2006-01-02")
	raw, err := json.Marshal(fortune)
	if err != nil {
		return err
	}
	_, err = sqlite.GetDB().Exec(
		`INSERT INTO group_fortunes (group_id, fortune_date, fortune_data)
		 VALUES (?, ?, ?)
		 ON CONFLICT(group_id, fortune_date) DO UPDATE SET fortune_data = excluded.fortune_data`,
		groupID, today, string(raw),
	)
	return err
}

func (m *Manager) AddUserDivination(groupID, userID, userName string, positiveCount int, cards []string) error {
	today := time.Now().Format("2006-01-02")
	cardsRaw, err := json.Marshal(cards)
	if err != nil {
		return err
	}
	_, err = sqlite.GetDB().Exec(
		`INSERT INTO group_rankings (group_id, user_id, user_name, positive_count, cards, ranking_date)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(group_id, user_id, ranking_date) DO UPDATE SET
		   user_name = excluded.user_name,
		   positive_count = excluded.positive_count,
		   cards = excluded.cards`,
		groupID, userID, userName, positiveCount, string(cardsRaw), today,
	)
	return err
}

func (m *Manager) GetGroupRanking(groupID string) ([]domain.GroupRanking, error) {
	today := time.Now().Format("2006-01-02")
	rows, err := sqlite.GetDB().Query(
		`SELECT user_id, user_name, positive_count, cards
		 FROM group_rankings
		 WHERE group_id = ? AND ranking_date = ?
		 ORDER BY positive_count DESC`,
		groupID, today,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.GroupRanking
	for rows.Next() {
		var r domain.GroupRanking
		var cardsRaw string
		if err := rows.Scan(&r.UserID, &r.UserName, &r.PositiveCount, &cardsRaw); err != nil {
			return nil, err
		}
		r.GroupID = groupID
		r.RankingDate = today
		_ = json.Unmarshal([]byte(cardsRaw), &r.Cards)
		out = append(out, r)
	}
	return out, rows.Err()
}

// AddPKRecord 添加一条 PK 对战记录。
func (m *Manager) AddPKRecord(
	groupID string,
	user1ID, user1Name string, user1Cards []map[string]interface{}, user1Score int,
	user2ID, user2Name string, user2Cards []map[string]interface{}, user2Score int,
	winnerID string,
) error {
	db := sqlite.GetDB()

	u1Raw, _ := json.Marshal(user1Cards)
	u2Raw, _ := json.Marshal(user2Cards)

	// winnerID == "draw" 表示平局，存为 NULL
	var winner interface{} = winnerID
	if winnerID == "draw" {
		winner = nil
	}

	if _, err := db.Exec(
		`INSERT INTO pk_records
		 (group_id, user1_id, user1_name, user1_cards, user1_score,
		  user2_id, user2_name, user2_cards, user2_score, winner_id)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		groupID, user1ID, user1Name, string(u1Raw), user1Score,
		user2ID, user2Name, string(u2Raw), user2Score, winner,
	); err != nil {
		return err
	}

	// 每个群保留最近 100 条
	_, err := db.Exec(
		`DELETE FROM pk_records WHERE group_id = ? AND id NOT IN (
		   SELECT id FROM pk_records WHERE group_id = ? ORDER BY id DESC LIMIT 100
		 )`,
		groupID, groupID,
	)
	return err
}

func (m *Manager) GetUserPKStats(groupID, userID string) (map[string]interface{}, error) {
	rows, err := sqlite.GetDB().Query(
		`SELECT winner_id FROM pk_records
		 WHERE group_id = ? AND (user1_id = ? OR user2_id = ?)`,
		groupID, userID, userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	total, wins := 0, 0
	for rows.Next() {
		var winnerID sql.NullString
		if err := rows.Scan(&winnerID); err != nil {
			return nil, err
		}
		total++
		if winnerID.Valid && winnerID.String == userID {
			wins++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	winRate := 0.0
	if total > 0 {
		winRate = float64(wins) / float64(total) * 100
	}

	return map[string]interface{}{
		"total":    total,
		"wins":     wins,
		"losses":   total - wins,
		"win_rate": fmt.Sprintf("%.1f", winRate),
	}, nil
}

