package sqlite

import (
	"database/sql"
	"encoding/json"
	"time"
)

// UserMemoryRepo 管理 user_memories 表。
type UserMemoryRepo struct {
	db *DB
}

func NewUserMemoryRepo(db *DB) *UserMemoryRepo {
	if db == nil {
		db = Default
	}
	return &UserMemoryRepo{db: db}
}

func (r *UserMemoryRepo) Get(userID string) (map[string]interface{}, error) {
	var raw string
	err := r.db.QueryRow(
		"SELECT memory_data FROM user_memories WHERE user_id = ?",
		userID,
	).Scan(&raw)
	if err == sql.ErrNoRows {
		return defaultMemory(userID), nil
	}
	if err != nil {
		return nil, err
	}

	out := make(map[string]interface{})
	if raw == "" {
		return defaultMemory(userID), nil
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return defaultMemory(userID), nil
	}
	if _, ok := out["user_id"]; !ok {
		out["user_id"] = userID
	}
	return out, nil
}

func (r *UserMemoryRepo) Save(userID string, memory map[string]interface{}) error {
	if memory == nil {
		memory = defaultMemory(userID)
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	memory["last_updated"] = now

	raw, err := json.Marshal(memory)
	if err != nil {
		return err
	}
	convCount := toInt(memory["conversation_count"])
	userName := toString(memory["user_name"])
	if userName == "" {
		userName = "朋友"
	}

	_, err = r.db.Exec(
		`INSERT INTO user_memories (user_id, user_name, memory_data, conversation_count, updated_at)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		   user_name = excluded.user_name,
		   memory_data = excluded.memory_data,
		   conversation_count = excluded.conversation_count,
		   updated_at = excluded.updated_at`,
		userID, userName, string(raw), convCount, now,
	)
	return err
}

func (r *UserMemoryRepo) Delete(userID string) error {
	_, err := r.db.Exec("DELETE FROM user_memories WHERE user_id = ?", userID)
	return err
}

func defaultMemory(userID string) map[string]interface{} {
	return map[string]interface{}{
		"user_id":             userID,
		"user_name":           "朋友",
		"conversation_count":  0,
		"basic_info":          map[string]interface{}{},
		"personality":         map[string]interface{}{},
		"life_context":        map[string]interface{}{},
		"interests":           []interface{}{},
		"conversation_summary": "",
		"preferences":         map[string]interface{}{},
	}
}

func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch s := v.(type) {
	case string:
		return s
	default:
		return ""
	}
}

func toInt(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}
