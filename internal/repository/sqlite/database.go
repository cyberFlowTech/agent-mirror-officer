package sqlite

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

var (
	instance *Database
	once     sync.Once
)

type Database struct {
	db   *sql.DB
	mu   sync.Mutex
	path string
}

func defaultDBPath() string {
	custom := os.Getenv("DATABASE_PATH")
	if custom != "" {
		return custom
	}
	return filepath.Join("data", "elena.db")
}

func GetDB() *Database {
	once.Do(func() {
		dbPath := defaultDBPath()
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatalf("无法创建数据目录 %s: %v", dir, err)
		}

		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			log.Fatalf("无法打开数据库 %s: %v", dbPath, err)
		}

		db.SetMaxOpenConns(1)

		for _, pragma := range []string{
			"PRAGMA journal_mode=WAL",
			"PRAGMA synchronous=NORMAL",
			"PRAGMA foreign_keys=ON",
			"PRAGMA cache_size=-8000",
			"PRAGMA temp_store=MEMORY",
			"PRAGMA mmap_size=67108864",
		} {
			if _, err := db.Exec(pragma); err != nil {
				log.Printf("⚠️ 设置 PRAGMA 失败: %s: %v", pragma, err)
			}
		}

		instance = &Database{db: db, path: dbPath}
		log.Printf("✅ SQLite 连接已建立 | 路径: %s", dbPath)
	})
	return instance
}

func (d *Database) DB() *sql.DB {
	return d.db
}

func (d *Database) Close() error {
	if d.db != nil {
		log.Println("🔒 SQLite 连接已关闭")
		return d.db.Close()
	}
	return nil
}

func (d *Database) Exec(query string, args ...interface{}) (sql.Result, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.db.Exec(query, args...)
}

func (d *Database) QueryRow(query string, args ...interface{}) *sql.Row {
	return d.db.QueryRow(query, args...)
}

func (d *Database) Query(query string, args ...interface{}) (*sql.Rows, error) {
	return d.db.Query(query, args...)
}

func (d *Database) WithTx(fn func(tx *sql.Tx) error) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	tx, err := d.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func (d *Database) InitTables() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	_, err := d.db.Exec(createTablesSQL)
	if err != nil {
		return fmt.Errorf("init tables: %w", err)
	}
	log.Println("✅ 数据库表初始化完成")
	return nil
}

const createTablesSQL = `
CREATE TABLE IF NOT EXISTS user_memories (
    user_id         TEXT PRIMARY KEY,
    user_name       TEXT DEFAULT '朋友',
    memory_data     TEXT NOT NULL DEFAULT '{}',
    conversation_count  INTEGER DEFAULT 0,
    created_at      TEXT DEFAULT (datetime('now', 'localtime')),
    updated_at      TEXT DEFAULT (datetime('now', 'localtime'))
);

CREATE TABLE IF NOT EXISTS conversation_buffer (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         TEXT NOT NULL,
    role            TEXT NOT NULL,
    content         TEXT NOT NULL,
    created_at      TEXT DEFAULT (datetime('now', 'localtime'))
);
CREATE INDEX IF NOT EXISTS idx_conv_buffer_user ON conversation_buffer(user_id);

CREATE TABLE IF NOT EXISTS extraction_log (
    user_id         TEXT PRIMARY KEY,
    last_extraction TEXT DEFAULT (datetime('now', 'localtime')),
    extraction_count INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS tarot_readings (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         TEXT NOT NULL,
    question        TEXT NOT NULL,
    cards           TEXT NOT NULL,
    interpretation  TEXT,
    created_at      TEXT DEFAULT (datetime('now', 'localtime'))
);
CREATE INDEX IF NOT EXISTS idx_tarot_user ON tarot_readings(user_id);
CREATE INDEX IF NOT EXISTS idx_tarot_user_id_desc ON tarot_readings(user_id, id DESC);

CREATE TABLE IF NOT EXISTS group_fortunes (
    group_id        TEXT NOT NULL,
    fortune_date    TEXT NOT NULL,
    fortune_data    TEXT NOT NULL,
    created_at      TEXT DEFAULT (datetime('now', 'localtime')),
    PRIMARY KEY (group_id, fortune_date)
);

CREATE TABLE IF NOT EXISTS group_rankings (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    group_id        TEXT NOT NULL,
    user_id         TEXT NOT NULL,
    user_name       TEXT NOT NULL,
    positive_count  INTEGER DEFAULT 0,
    cards           TEXT NOT NULL,
    ranking_date    TEXT NOT NULL,
    created_at      TEXT DEFAULT (datetime('now', 'localtime')),
    UNIQUE(group_id, user_id, ranking_date)
);
CREATE INDEX IF NOT EXISTS idx_ranking_group_date ON group_rankings(group_id, ranking_date);

CREATE TABLE IF NOT EXISTS pk_records (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    group_id        TEXT NOT NULL,
    user1_id        TEXT NOT NULL,
    user1_name      TEXT NOT NULL,
    user1_cards     TEXT NOT NULL,
    user1_score     INTEGER NOT NULL,
    user2_id        TEXT NOT NULL,
    user2_name      TEXT NOT NULL,
    user2_cards     TEXT NOT NULL,
    user2_score     INTEGER NOT NULL,
    winner_id       TEXT,
    created_at      TEXT DEFAULT (datetime('now', 'localtime'))
);
CREATE INDEX IF NOT EXISTS idx_pk_group ON pk_records(group_id);

CREATE TABLE IF NOT EXISTS user_balances (
    user_id         TEXT PRIMARY KEY,
    balance         REAL DEFAULT 0.0,
    total_recharged REAL DEFAULT 0.0,
    total_spent     REAL DEFAULT 0.0,
    updated_at      TEXT DEFAULT (datetime('now', 'localtime'))
);

CREATE TABLE IF NOT EXISTS user_wallets (
    user_id         TEXT PRIMARY KEY,
    wallet_index    INTEGER UNIQUE NOT NULL,
    address         TEXT UNIQUE NOT NULL,
    created_at      TEXT DEFAULT (datetime('now', 'localtime'))
);

CREATE TABLE IF NOT EXISTS recharge_orders (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         TEXT NOT NULL,
    order_id        TEXT UNIQUE NOT NULL,
    amount          REAL NOT NULL,
    deposit_address TEXT,
    status          TEXT DEFAULT 'pending',
    tx_hash         TEXT,
    sweep_tx_hash   TEXT,
    from_address    TEXT,
    created_at      TEXT DEFAULT (datetime('now', 'localtime')),
    confirmed_at    TEXT,
    expired_at      TEXT
);
CREATE INDEX IF NOT EXISTS idx_recharge_user ON recharge_orders(user_id);
CREATE INDEX IF NOT EXISTS idx_recharge_status ON recharge_orders(status);
CREATE INDEX IF NOT EXISTS idx_recharge_deposit ON recharge_orders(deposit_address);

CREATE TABLE IF NOT EXISTS spend_records (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         TEXT NOT NULL,
    feature         TEXT NOT NULL,
    amount          REAL NOT NULL,
    created_at      TEXT DEFAULT (datetime('now', 'localtime'))
);
CREATE INDEX IF NOT EXISTS idx_spend_user ON spend_records(user_id);

CREATE TABLE IF NOT EXISTS daily_usage (
    user_id         TEXT NOT NULL,
    usage_date      TEXT NOT NULL,
    tarot_count     INTEGER DEFAULT 0,
    chat_count      INTEGER DEFAULT 0,
    PRIMARY KEY (user_id, usage_date)
);

CREATE TABLE IF NOT EXISTS proactive_schedule (
    user_id         TEXT NOT NULL,
    trigger_type    TEXT NOT NULL,
    next_trigger    TEXT NOT NULL,
    last_sent       TEXT,
    enabled         INTEGER DEFAULT 1,
    PRIMARY KEY (user_id, trigger_type)
);

CREATE TABLE IF NOT EXISTS chat_history (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id     TEXT NOT NULL,
    role        TEXT NOT NULL,
    content     TEXT NOT NULL,
    created_at  TEXT DEFAULT (datetime('now', 'localtime'))
);
CREATE INDEX IF NOT EXISTS idx_chat_history_user ON chat_history(user_id);

CREATE TABLE IF NOT EXISTS decision_journal (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    group_id            TEXT NOT NULL,
    topic               TEXT NOT NULL,
    mode                TEXT NOT NULL DEFAULT 'advisor',
    recommendation      TEXT NOT NULL,
    mva                 TEXT NOT NULL,
    counter_example     TEXT,
    success_range       TEXT,
    confidence          TEXT,
    owner               TEXT,
    due_at              TEXT,
    status              TEXT NOT NULL DEFAULT 'pending',
    outcome             TEXT,
    created_at          TEXT DEFAULT (datetime('now', 'localtime')),
    updated_at          TEXT DEFAULT (datetime('now', 'localtime'))
);
CREATE INDEX IF NOT EXISTS idx_decision_journal_group_created ON decision_journal(group_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_decision_journal_status_due ON decision_journal(status, due_at);
CREATE INDEX IF NOT EXISTS idx_decision_journal_owner_status ON decision_journal(owner, status);
`
