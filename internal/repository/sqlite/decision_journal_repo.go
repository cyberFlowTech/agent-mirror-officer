package sqlite

// DecisionJournalEntry 表示一条决策日志记录。
type DecisionJournalEntry struct {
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
