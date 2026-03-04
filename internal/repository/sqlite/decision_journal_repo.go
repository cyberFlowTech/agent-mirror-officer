package sqlite

import "fmt"

// DecisionJournalEntry 表示一条决策日志记录。
type DecisionJournalEntry struct {
	ID             int64
	GroupID        string
	Topic          string
	Mode           string
	Recommendation string
	MVA            string
	CounterExample string
	SuccessRange   string
	Confidence     string
	Owner          string
	DueAt          string
	Status         string
	Outcome        string
}

// DecisionJournalRepo 管理 decision_journal 表。
type DecisionJournalRepo struct {
	db *Database
}

func NewDecisionJournalRepo(db *Database) *DecisionJournalRepo {
	if db == nil {
		db = GetDB()
	}
	return &DecisionJournalRepo{db: db}
}

func (r *DecisionJournalRepo) Create(entry DecisionJournalEntry) error {
	if entry.Mode == "" {
		entry.Mode = "advisor"
	}
	if entry.Status == "" {
		entry.Status = "pending"
	}
	if entry.MVA == "" {
		entry.MVA = "待补充"
	}

	_, err := r.db.Exec(
		`INSERT INTO decision_journal (
			group_id, topic, mode, recommendation, mva, counter_example,
			success_range, confidence, owner, due_at, status, outcome
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		entry.GroupID,
		entry.Topic,
		entry.Mode,
		entry.Recommendation,
		entry.MVA,
		entry.CounterExample,
		entry.SuccessRange,
		entry.Confidence,
		entry.Owner,
		entry.DueAt,
		entry.Status,
		entry.Outcome,
	)
	return err
}

// ListDuePending 返回到期且待复盘的记录。
func (r *DecisionJournalRepo) ListDuePending(now string, limit int) ([]DecisionJournalEntry, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.Query(
		`SELECT id, group_id, topic, mode, recommendation, mva, counter_example,
		        success_range, confidence, owner, due_at, status, outcome
		   FROM decision_journal
		  WHERE status = 'pending'
		    AND due_at IS NOT NULL
		    AND TRIM(due_at) <> ''
		    AND due_at <= ?
		  ORDER BY due_at ASC
		  LIMIT ?`,
		now, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]DecisionJournalEntry, 0, limit)
	for rows.Next() {
		var e DecisionJournalEntry
		if err := rows.Scan(
			&e.ID, &e.GroupID, &e.Topic, &e.Mode, &e.Recommendation, &e.MVA, &e.CounterExample,
			&e.SuccessRange, &e.Confidence, &e.Owner, &e.DueAt, &e.Status, &e.Outcome,
		); err != nil {
			return nil, err
		}
		items = append(items, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

// MarkReviewRequested 将状态从 pending 改为 review_requested，避免重复提醒。
func (r *DecisionJournalRepo) MarkReviewRequested(id int64) error {
	res, err := r.db.Exec(
		`UPDATE decision_journal
		    SET status = 'review_requested',
		        updated_at = datetime('now', 'localtime')
		  WHERE id = ? AND status = 'pending'`,
		id,
	)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("decision_journal id=%d not pending", id)
	}
	return nil
}

// MarkOutcome 更新复盘结果。
func (r *DecisionJournalRepo) MarkOutcome(id int64, status, outcome string) error {
	if status == "" {
		status = "done"
	}
	_, err := r.db.Exec(
		`UPDATE decision_journal
		    SET status = ?, outcome = ?, updated_at = datetime('now', 'localtime')
		  WHERE id = ?`,
		status, outcome, id,
	)
	return err
}
