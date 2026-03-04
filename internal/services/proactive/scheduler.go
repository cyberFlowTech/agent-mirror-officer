package proactive

import (
	"fmt"
	"log"
	"sync"
	"time"

	"history-mirror-officer-go/internal/config"
	"history-mirror-officer-go/internal/repository/sqlite"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

const (
	TriggerDailyFortune = "daily_fortune" // 每天中午 12 点推送今日运势
	TriggerBirthday     = "birthday"      // 生日当天 10 点推送祝福
	TriggerSolarTerm    = "solar_term"    // 节气当天 8 点推送提醒
	TriggerFollowup     = "followup"      // 占卜后 3 天，15 点回访
)

// Scheduler 管理用户级别的主动消息推送，按 proactive_schedule 表中的计划定时触发。
type Scheduler struct {
	cfg     *config.Config
	bot     *agentsdk.AgentAPI
	stopCh  chan struct{}
	running bool
	mu      sync.Mutex
}

func NewScheduler(cfg *config.Config) *Scheduler {
	return &Scheduler{
		cfg:    cfg,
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
		return fmt.Errorf("主动消息调度已在运行")
	}
	s.running = true
	s.mu.Unlock()

	go s.scheduleLoop()
	log.Println("📅 主动消息调度已启动 | 每分钟检查一次")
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
	log.Println("📅 主动消息调度已停止")
	return nil
}

// EnableUser 为用户开启主动消息推送，默认创建"每日运势"定时任务（明天中午 12 点首次触发）。
func (s *Scheduler) EnableUser(userID string) error {
	db := sqlite.GetDB()
	now := time.Now()

	tomorrow := now.AddDate(0, 0, 1)
	dailyTrigger := time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 12, 0, 0, 0, now.Location())

	_, err := db.Exec(
		`INSERT INTO proactive_schedule (user_id, trigger_type, next_trigger, enabled)
		 VALUES (?, ?, ?, 1)
		 ON CONFLICT(user_id, trigger_type) DO UPDATE SET enabled = 1`,
		userID, TriggerDailyFortune, dailyTrigger.Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return fmt.Errorf("开启主动推送失败: %w", err)
	}

	log.Printf("📅 开启主动推送 | 用户: %s", userID)
	return nil
}

// DisableUser 关闭该用户的所有主动消息推送。
func (s *Scheduler) DisableUser(userID string) error {
	db := sqlite.GetDB()
	_, err := db.Exec(
		"UPDATE proactive_schedule SET enabled = 0 WHERE user_id = ?",
		userID,
	)
	if err != nil {
		return fmt.Errorf("关闭主动推送失败: %w", err)
	}
	log.Printf("📅 关闭主动推送 | 用户: %s", userID)
	return nil
}

// IsEnabled 检查用户是否有任何处于活跃状态的主动推送。
func (s *Scheduler) IsEnabled(userID string) (bool, error) {
	db := sqlite.GetDB()
	var count int
	err := db.QueryRow(
		"SELECT COUNT(*) FROM proactive_schedule WHERE user_id = ? AND enabled = 1",
		userID,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("查询推送状态失败: %w", err)
	}
	return count > 0, nil
}

// ScheduleFollowup 在用户完成一次占卜后，安排 3 天后 15 点的回访消息。
func (s *Scheduler) ScheduleFollowup(userID string) error {
	db := sqlite.GetDB()
	now := time.Now()
	followup := now.AddDate(0, 0, 3)
	triggerAt := time.Date(followup.Year(), followup.Month(), followup.Day(), 15, 0, 0, 0, now.Location())

	_, err := db.Exec(
		`INSERT INTO proactive_schedule (user_id, trigger_type, next_trigger, enabled)
		 VALUES (?, ?, ?, 1)
		 ON CONFLICT(user_id, trigger_type) DO UPDATE SET
		   next_trigger = excluded.next_trigger, enabled = 1`,
		userID, TriggerFollowup, triggerAt.Format("2006-01-02 15:04:05"),
	)
	if err != nil {
		return fmt.Errorf("安排回访推送失败: %w", err)
	}
	log.Printf("📅 安排回访推送 | 用户: %s | 触发时间: %s", userID, triggerAt.Format("2006-01-02 15:04"))
	return nil
}

func (s *Scheduler) scheduleLoop() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			if err := s.checkAndFire(); err != nil {
				log.Printf("📅 调度检查出错: %v", err)
			}
		}
	}
}

// checkAndFire 扫描所有已到触发时间的主动消息任务，逐一执行并推进下次触发时间。
func (s *Scheduler) checkAndFire() error {
	db := sqlite.GetDB()
	now := time.Now().Format("2006-01-02 15:04:05")

	rows, err := db.Query(
		`SELECT user_id, trigger_type, next_trigger FROM proactive_schedule
		 WHERE enabled = 1 AND next_trigger <= ?`,
		now,
	)
	if err != nil {
		return fmt.Errorf("查询到期任务失败: %w", err)
	}
	defer rows.Close()

	type task struct {
		userID      string
		triggerType string
		nextTrigger string
	}

	var tasks []task
	for rows.Next() {
		var t task
		if err := rows.Scan(&t.userID, &t.triggerType, &t.nextTrigger); err != nil {
			log.Printf("📅 扫描行失败: %v", err)
			continue
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, t := range tasks {
		s.fireTask(t.userID, t.triggerType)
		s.advanceNextTrigger(t.userID, t.triggerType)
	}

	return nil
}

func (s *Scheduler) fireTask(userID, triggerType string) {
	s.mu.Lock()
	bot := s.bot
	s.mu.Unlock()

	if bot == nil {
		log.Printf("📅 Bot 未设置，跳过推送 | 用户: %s | 类型: %s", userID, triggerType)
		return
	}

	var text string
	switch triggerType {
	case TriggerDailyFortune:
		text = "🌟 嗨，新的一天到了！\n\n要不要来一次塔罗占卜，看看今天的整体趋势？直接发 /tarot 就好～"
	case TriggerBirthday:
		text = "🎂 生日快乐！今天是属于你的特别日子～\n\n要不要让我用塔罗牌为你的新一岁做个预测呢？发送 /tarot 开始吧！"
	case TriggerSolarTerm:
		text = "🌿 节气到了，天地之气正在转换～\n\n如果你想看这段时间的趋势变化，随时发 /tarot 我来帮你解读。"
	case TriggerFollowup:
		text = "👋 嗨，上次占卜已经过去几天了，你感觉准不准呀？\n\n如果有新的疑问，随时可以再找我聊聊，或者发送 /tarot 再来一次占卜～"
	default:
		log.Printf("📅 未知触发类型: %s", triggerType)
		return
	}

	// TODO: 需要 chatID 才能通过 bot.Send() 推送消息，当前数据表未存储 chatID。
	// 生产环境应在用户首次交互时记录 user_id → chatID 的映射，此处可改为：
	//   msg := agentsdk.NewMessage(chatID, text)
	//   bot.Send(msg)
	_ = text
	log.Printf("📅 触发主动消息 | 用户: %s | 类型: %s", userID, triggerType)
}

// advanceNextTrigger 根据触发类型计算下一次触发时间，并更新数据库。
func (s *Scheduler) advanceNextTrigger(userID, triggerType string) {
	db := sqlite.GetDB()
	now := time.Now()

	var nextTrigger time.Time
	switch triggerType {
	case TriggerDailyFortune:
		tomorrow := now.AddDate(0, 0, 1)
		nextTrigger = time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 12, 0, 0, 0, now.Location())

	case TriggerBirthday:
		nextYear := now.AddDate(1, 0, 0)
		nextTrigger = time.Date(nextYear.Year(), nextYear.Month(), nextYear.Day(), 10, 0, 0, 0, now.Location())

	case TriggerSolarTerm:
		// TODO: 接入农历/节气库计算准确的下一个节气日期，暂用 15 天近似
		future := now.AddDate(0, 0, 15)
		nextTrigger = time.Date(future.Year(), future.Month(), future.Day(), 8, 0, 0, 0, now.Location())

	case TriggerFollowup:
		// 回访只触发一次，触发后直接禁用
		_, _ = db.Exec(
			`UPDATE proactive_schedule SET enabled = 0, last_sent = datetime('now','localtime')
			 WHERE user_id = ? AND trigger_type = ?`,
			userID, triggerType,
		)
		return

	default:
		return
	}

	_, err := db.Exec(
		`UPDATE proactive_schedule SET next_trigger = ?, last_sent = datetime('now','localtime')
		 WHERE user_id = ? AND trigger_type = ?`,
		nextTrigger.Format("2006-01-02 15:04:05"), userID, triggerType,
	)
	if err != nil {
		log.Printf("📅 更新触发时间失败 | 用户: %s | 类型: %s | err: %v", userID, triggerType, err)
	}
}
