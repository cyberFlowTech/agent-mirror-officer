package review

import (
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"history-mirror-officer-go/internal/repository/sqlite"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

// Scheduler 扫描到期决策并发送复盘提醒。
type Scheduler struct {
	bot     *agentsdk.AgentAPI
	stopCh  chan struct{}
	running bool
	mu      sync.Mutex
}

func NewScheduler() *Scheduler {
	return &Scheduler{
		stopCh: make(chan struct{}),
	}
}

func (s *Scheduler) SetBot(bot *agentsdk.AgentAPI) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.bot = bot
}

func (s *Scheduler) Start() error {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return fmt.Errorf("review scheduler already running")
	}
	s.running = true
	s.mu.Unlock()

	go s.loop()
	log.Println("⏰ 决策复盘调度已启动 | 每小时检查一次")
	return nil
}

func (s *Scheduler) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return nil
	}
	close(s.stopCh)
	s.running = false
	log.Println("⏰ 决策复盘调度已停止")
	return nil
}

func (s *Scheduler) loop() {
	_ = s.checkAndNotify()
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			_ = s.checkAndNotify()
		}
	}
}

func (s *Scheduler) checkAndNotify() error {
	s.mu.Lock()
	bot := s.bot
	s.mu.Unlock()
	if bot == nil {
		return nil
	}

	repo := sqlite.NewDecisionJournalRepo(nil)
	now := time.Now().Format("2006-01-02 15:04:05")
	items, err := repo.ListDuePending(now, 100)
	if err != nil {
		log.Printf("[Review] 查询到期决策失败: %v", err)
		return err
	}
	if len(items) == 0 {
		return nil
	}

	for _, e := range items {
		if strings.TrimSpace(e.GroupID) == "" {
			continue
		}
		text := buildReviewReminder(e)
		msg := agentsdk.NewMessage(e.GroupID, text)
		if _, err := bot.Send(msg); err != nil {
			log.Printf("[Review] 发送复盘提醒失败 id=%d group=%s: %v", e.ID, e.GroupID, err)
			continue
		}
		if err := repo.MarkReviewRequested(e.ID); err != nil {
			log.Printf("[Review] 更新复盘提醒状态失败 id=%d: %v", e.ID, err)
		}
	}
	return nil
}

func buildReviewReminder(e sqlite.DecisionJournalEntry) string {
	topic := strings.TrimSpace(e.Topic)
	if topic == "" {
		topic = "（未记录议题）"
	}
	mva := strings.TrimSpace(e.MVA)
	if mva == "" {
		mva = "（未记录 MVA）"
	}
	return fmt.Sprintf(
		"⏰ 决策复盘时间到了\n\n#%d 议题：%s\n建议动作：%s\n\n请用命令回复：\n/review %d 达标 [备注]\n/review %d 未达标 [备注]\n/review %d 止损 [备注]",
		e.ID, topic, mva, e.ID, e.ID, e.ID,
	)
}

