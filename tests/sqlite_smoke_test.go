// 阶段2 验收：旧 SQLite 库可直接打开，建表与 Python 一致。
package tests

import (
	"os"
	"path/filepath"
	"testing"

	"history-mirror-officer-go/internal/repository/sqlite"

	_ "modernc.org/sqlite"
)

func TestInitTables_Smoke(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "elena.db")

	db := &sqlite.DB{}
	if err := db.Open(path); err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	if err := db.InitTables(); err != nil {
		t.Fatalf("InitTables: %v", err)
	}

	// 验证 14 张表存在
	tables := []string{
		"user_memories", "conversation_buffer", "extraction_log",
		"tarot_readings", "chat_history", "group_fortunes", "group_rankings",
		"pk_records", "user_balances", "user_wallets", "recharge_orders",
		"spend_records", "daily_usage", "proactive_schedule",
	}
	for _, name := range tables {
		var cnt int
		err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&cnt)
		if err != nil {
			t.Errorf("check table %s: %v", name, err)
			continue
		}
		if cnt != 1 {
			t.Errorf("table %s: expected 1, got %d", name, cnt)
		}
	}
}

// TestOpenExistingDB 使用现有库路径时仅打开、不覆盖（可用于旧库兼容验证）。
func TestOpenExistingDB(t *testing.T) {
	if os.Getenv("ELENA_DB_PATH") == "" {
		t.Skip("set ELENA_DB_PATH to test with existing DB")
	}
	path := os.Getenv("ELENA_DB_PATH")
	db := &sqlite.DB{}
	if err := db.Open(path); err != nil {
		t.Fatalf("Open existing: %v", err)
	}
	defer db.Close()
	// 仅验证能查询
	var n int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table'").Scan(&n); err != nil {
		t.Fatalf("query: %v", err)
	}
	t.Logf("existing DB has %d objects", n)
}
