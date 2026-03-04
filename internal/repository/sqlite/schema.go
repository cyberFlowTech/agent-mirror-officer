// Package sqlite 提供与旧 Python 项目强兼容的 SQLite 建表与 DAO。
package sqlite

// CreateTablesSQL 与 db/database.py + services/chat_history.py 表结构强兼容（含 15 表）。
const CreateTablesSQL = `
-- user_memories
CREATE TABLE IF NOT EXISTS user_memories (
    user_id         TEXT PRIMARY KEY,
    user_name       TEXT DEFAULT '朋友',
    memory_data     TEXT NOT NULL DEFAULT '{}',
    conversation_count  INTEGER DEFAULT 0,
    created_at      TEXT DEFAULT (datetime('now', 'localtime')),
    updated_at      TEXT DEFAULT (datetime('now', 'localtime'))
);

-- conversation_buffer
CREATE TABLE IF NOT EXISTS conversation_buffer (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         TEXT NOT NULL,
    role            TEXT NOT NULL,
    content         TEXT NOT NULL,
    created_at      TEXT DEFAULT (datetime('now', 'localtime'))
);
CREATE INDEX IF NOT EXISTS idx_conv_buffer_user ON conversation_buffer(user_id);

-- extraction_log
CREATE TABLE IF NOT EXISTS extraction_log (
    user_id         TEXT PRIMARY KEY,
    last_extraction TEXT DEFAULT (datetime('now', 'localtime')),
    extraction_count INTEGER DEFAULT 0
);

-- tarot_readings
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

-- chat_history
CREATE TABLE IF NOT EXISTS chat_history (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id     TEXT NOT NULL,
    role        TEXT NOT NULL,
    content     TEXT NOT NULL,
    created_at  TEXT DEFAULT (datetime('now', 'localtime'))
);
CREATE INDEX IF NOT EXISTS idx_chat_history_user ON chat_history(user_id);

-- group_fortunes
CREATE TABLE IF NOT EXISTS group_fortunes (
    group_id        TEXT NOT NULL,
    fortune_date    TEXT NOT NULL,
    fortune_data    TEXT NOT NULL,
    created_at      TEXT DEFAULT (datetime('now', 'localtime')),
    PRIMARY KEY (group_id, fortune_date)
);

-- group_rankings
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

-- pk_records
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

-- user_balances
CREATE TABLE IF NOT EXISTS user_balances (
    user_id         TEXT PRIMARY KEY,
    balance         REAL DEFAULT 0.0,
    total_recharged REAL DEFAULT 0.0,
    total_spent     REAL DEFAULT 0.0,
    updated_at      TEXT DEFAULT (datetime('now', 'localtime'))
);

-- user_wallets
CREATE TABLE IF NOT EXISTS user_wallets (
    user_id         TEXT PRIMARY KEY,
    wallet_index    INTEGER UNIQUE NOT NULL,
    address         TEXT UNIQUE NOT NULL,
    created_at      TEXT DEFAULT (datetime('now', 'localtime'))
);

-- recharge_orders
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

-- spend_records
CREATE TABLE IF NOT EXISTS spend_records (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id         TEXT NOT NULL,
    feature         TEXT NOT NULL,
    amount          REAL NOT NULL,
    created_at      TEXT DEFAULT (datetime('now', 'localtime'))
);
CREATE INDEX IF NOT EXISTS idx_spend_user ON spend_records(user_id);

-- daily_usage
CREATE TABLE IF NOT EXISTS daily_usage (
    user_id         TEXT NOT NULL,
    usage_date      TEXT NOT NULL,
    tarot_count     INTEGER DEFAULT 0,
    chat_count      INTEGER DEFAULT 0,
    PRIMARY KEY (user_id, usage_date)
);

-- proactive_schedule
CREATE TABLE IF NOT EXISTS proactive_schedule (
    user_id         TEXT NOT NULL,
    trigger_type    TEXT NOT NULL,
    next_trigger    TEXT NOT NULL,
    last_sent       TEXT,
    enabled         INTEGER DEFAULT 1,
    PRIMARY KEY (user_id, trigger_type)
);

-- decision_journal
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
CREATE INDEX IF NOT EXISTS idx_decision_journal_group_created
ON decision_journal(group_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_decision_journal_status_due
ON decision_journal(status, due_at);
CREATE INDEX IF NOT EXISTS idx_decision_journal_owner_status
ON decision_journal(owner, status);
`
