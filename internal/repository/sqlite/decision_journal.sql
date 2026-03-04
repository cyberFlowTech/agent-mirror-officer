-- decision_journal: 记录历史镜像建议、验证动作与复盘结果。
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

