package app

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"history-mirror-officer-go/internal/config"
	"history-mirror-officer-go/internal/handlers"
	"history-mirror-officer-go/internal/repository/sqlite"
	"history-mirror-officer-go/internal/services"
	"history-mirror-officer-go/internal/services/chat"
	"history-mirror-officer-go/internal/services/memory"
	"history-mirror-officer-go/internal/services/review"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

func Bootstrap() {
	// 先读取 .env，再按 DEPLOY_ENV 统一映射运行环境。
	config.LoadDotEnv()
	config.ApplyDeployEnv()

	agentCfg, err := agentsdk.NewAgentConfigFromEnv()
	if err != nil {
		log.Fatalf("Agent 配置加载失败: %v", err)
	}

	cfg := config.Load()
	log.Println(cfg.Summary())

	handlers.Cfg = cfg

	db := sqlite.GetDB()
	if err := db.InitTables(); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	log.Println("✅ SQLite 数据库初始化完成")

	rt := services.NewRuntime(cfg)
	handlers.RT = rt

	_ = os.Setenv("RUNTIME_MODE", cfg.RuntimeMode)
	agentCfg.RuntimeMode = cfg.RuntimeMode

	agent, err := agentsdk.NewZapryAgent(agentCfg)
	if err != nil {
		log.Fatalf("Agent 创建失败: %v", err)
	}

	if source, loadErr := loadProfileSource(); loadErr != nil {
		log.Fatalf("[Bootstrap] profileSource 加载失败，停止启动（请检查 SOUL.md / skills/*/SKILL.md）: %v", loadErr)
	} else {
		agent.SetProfileSource(source)
		log.Printf("[Bootstrap] profileSource 已加载 snapshot=%s skills=%d", source.SnapshotID, len(source.Skills))

		// 兼容兜底：保留原 Runtime 聊天链路（主要用于群聊场景）
		prompt := agentsdk.BuildRuntimeSystemPromptFromSource(source)
		elena := chat.NewElenaAI(cfg.OpenAIAPIKey, cfg.OpenAIBaseURL, cfg.OpenAIModel)
		rt.SetChatRunner(prompt, elena.BuildLLMFunc())
		rt.SetMemory(memory.NewUserMemoryManager())

		// 切换到 SDK 自动模式：记忆 + 自然对话 + Persona Tick 自动托管
		toolRegistry := chat.BuildToolRegistry(&chat.ToolDeps{})
		guardrailMgr := chat.BuildGuardrailManager()
		elena.SetToolRegistry(toolRegistry)
		elena.SetGuardrails(guardrailMgr)

		autoRuntime, autoErr := agentsdk.EnableAutoConversation(agent, agentsdk.AutoConversationOptions{
			LLMFn:        elena.BuildLLMFunc(),
			ToolRegistry: toolRegistry,
			Guardrails:   guardrailMgr,
			LoopMaxTurns: 5,
		})
		if autoErr != nil {
			log.Fatalf("[Bootstrap] 自动会话模式启用失败: %v", autoErr)
		}
		handlers.SetAutoConversationRuntime(autoRuntime)
		log.Println("✅ 自动会话模式已启用（记忆+拟人化）")
	}

	registerAllHandlers(agent)
	registerLifecycle(agent, review.NewScheduler())
	registerErrorHandler(agent)

	log.Println("[Bootstrap] 启动完成，开始监听...")
	agent.Run()
}

func registerAllHandlers(agent *agentsdk.ZapryAgent) {
	agent.AddCommand("start", handlers.StartCommand)
	agent.AddCommand("help", handlers.HelpCommand)
	agent.AddCommand("intro", handlers.IntroCommand)
	agent.AddCommand("about", handlers.IntroCommand)
	agent.AddCommand("mirror", handlers.MirrorCommand)
	agent.AddCommand("photo", handlers.PhotoCommand)
	agent.AddCommand("photoplan", handlers.PhotoPlanCommand)
	agent.AddCommand("photoparams", handlers.PhotoParamsCommand)
	agent.AddCommand("photo_url", handlers.PhotoURLCommand)
	agent.AddCommand("mbti", handlers.MBTICommand)
	agent.AddCommand("duel", handlers.DuelCommand)
	agent.AddCommand("roast", handlers.RoastCommand)
	agent.AddCommand("review", handlers.ReviewCommand)
	agent.AddCommand("play", handlers.PlayCommand)
	agent.AddCommand("snapshot", handlers.SnapshotCommand)
	agent.AddCommand("devil", handlers.DevilCommand)
	agent.AddCommand("crossroad", handlers.CrossroadCommand)
	agent.AddCommand("failsafe", handlers.FailsafeCommand)
	agent.AddCommand("radar", handlers.RadarCommand)
	agent.AddCommand("tempo", handlers.TempoCommand)
	agent.AddCommand("wager", handlers.WagerCommand)
	agent.AddCommand("easter", handlers.EasterCommand)
	agent.AddCommand("event", handlers.EventCommand)
	agent.AddCommand("challenge", handlers.ChallengeCommand)
	agent.AddCommand("dice", handlers.DiceCommand)
	agent.AddCommand("coin", handlers.CoinCommand)

	agent.AddMessage("private", handlers.HandlePrivateMessage)
	agent.AddMessage("group", handlers.HandleGroupMention)
}

func registerLifecycle(agent *agentsdk.ZapryAgent, reviewScheduler *review.Scheduler) {
	agent.OnPostInit(func(zb *agentsdk.ZapryAgent) {
		registerBotCommands(zb)
		go func() {
			// 某些平台在初始化瞬间调用 setMyCommands 可能失败，这里做一次延迟重试。
			time.Sleep(2 * time.Second)
			registerBotCommands(zb)
		}()
		reviewScheduler.SetBot(zb.Bot)
		if err := reviewScheduler.Start(); err != nil {
			log.Printf("[Bootstrap] 启动复盘调度失败: %v", err)
		}
	})

	agent.OnPostShutdown(func(zb *agentsdk.ZapryAgent) {
		_ = reviewScheduler.Stop()
		db := sqlite.GetDB()
		_ = db.Close()

		log.Println("[Bootstrap] 所有服务已停止")
	})
}

func registerBotCommands(agent *agentsdk.ZapryAgent) {
	if agent == nil || agent.Bot == nil {
		log.Printf("[Bootstrap] 命令菜单注册跳过：bot 未就绪")
		return
	}
	full := []agentsdk.BotCommand{
		agentsdk.BotCommand{Command: "start", Description: "认识历史镜像官"},
		agentsdk.BotCommand{Command: "mirror", Description: "历史镜像分析"},
		agentsdk.BotCommand{Command: "photo", Description: "摄影分析建议"},
		agentsdk.BotCommand{Command: "photoplan", Description: "拍摄计划拆解"},
		agentsdk.BotCommand{Command: "photoparams", Description: "拍摄参数建议"},
		agentsdk.BotCommand{Command: "photo_url", Description: "通过链接分析照片"},
		agentsdk.BotCommand{Command: "mbti", Description: "查看固定MBTI"},
		agentsdk.BotCommand{Command: "duel", Description: "A/B 路线对战"},
		agentsdk.BotCommand{Command: "roast", Description: "反方审计找盲点"},
		agentsdk.BotCommand{Command: "review", Description: "提交决策复盘结果"},
		agentsdk.BotCommand{Command: "snapshot", Description: "10秒快照"},
		agentsdk.BotCommand{Command: "devil", Description: "反方视角"},
		agentsdk.BotCommand{Command: "crossroad", Description: "A/B代价对比"},
		agentsdk.BotCommand{Command: "failsafe", Description: "止损优先"},
		agentsdk.BotCommand{Command: "radar", Description: "决策盲点雷达"},
		agentsdk.BotCommand{Command: "tempo", Description: "决策节奏器"},
		agentsdk.BotCommand{Command: "wager", Description: "赔率声明"},
		agentsdk.BotCommand{Command: "event", Description: "历史事件卡"},
		agentsdk.BotCommand{Command: "challenge", Description: "决策挑战题"},
		agentsdk.BotCommand{Command: "play", Description: "查看互动命令菜单"},
		agentsdk.BotCommand{Command: "intro", Description: "查看历史镜像官介绍"},
		agentsdk.BotCommand{Command: "help", Description: "查看历史镜像分析帮助"},
	}

	// 先尝试全量命令，失败则重试；仍失败则降级核心命令，避免客户端菜单为空。
	for i := 1; i <= 3; i++ {
		setCmd := agentsdk.NewSetMyCommands(full...)
		if _, err := agent.Bot.Request(setCmd); err == nil {
			log.Printf("✅ Bot 命令菜单已注册（full, %d 条）", len(full))
			return
		} else {
			log.Printf("[Bootstrap] 命令菜单注册失败（full, attempt=%d）: %v", i, err)
			time.Sleep(time.Duration(i) * 300 * time.Millisecond)
		}
	}

	core := []agentsdk.BotCommand{
		{Command: "start", Description: "认识历史镜像官"},
		{Command: "help", Description: "查看使用说明"},
		{Command: "mirror", Description: "历史镜像分析"},
		{Command: "photo", Description: "摄影分析建议"},
		{Command: "photoplan", Description: "拍摄计划拆解"},
		{Command: "photoparams", Description: "拍摄参数建议"},
		{Command: "photo_url", Description: "通过链接分析照片"},
		{Command: "duel", Description: "A/B 路线对战"},
		{Command: "roast", Description: "反方审计"},
		{Command: "review", Description: "提交复盘结果"},
		{Command: "mbti", Description: "查看人格风格"},
		{Command: "play", Description: "查看互动命令"},
	}
	setCore := agentsdk.NewSetMyCommands(core...)
	if _, err := agent.Bot.Request(setCore); err != nil {
		log.Printf("[Bootstrap] 命令菜单注册失败（core fallback）: %v", err)
		// 最终兜底：使用最小英文命令集，尽量规避客户端/平台兼容问题导致的全量失败。
		minimal := []agentsdk.BotCommand{
			{Command: "start", Description: "start"},
			{Command: "help", Description: "help"},
			{Command: "mirror", Description: "mirror analysis"},
			{Command: "photo", Description: "photo analysis"},
			{Command: "photo_url", Description: "photo by URL"},
			{Command: "review", Description: "submit review"},
		}
		setMinimal := agentsdk.NewSetMyCommands(minimal...)
		if _, minErr := agent.Bot.Request(setMinimal); minErr != nil {
			log.Printf("[Bootstrap] 命令菜单注册失败（minimal fallback）: %v", minErr)
			return
		}
		log.Printf("✅ Bot 命令菜单已注册（minimal fallback, %d 条）", len(minimal))
		return
	}
	log.Printf("✅ Bot 命令菜单已注册（core fallback, %d 条）", len(core))
}

func registerErrorHandler(agent *agentsdk.ZapryAgent) {
	agent.OnError(func(api *agentsdk.AgentAPI, update agentsdk.Update, err error) {
		log.Printf("[Error] %v", err)
		if update.Message != nil && update.Message.Chat != nil {
			chatID := update.Message.Chat.ID
			msg := agentsdk.NewMessage(chatID, handlers.MsgGenericError)
			if _, sendErr := api.Send(msg); sendErr != nil {
				log.Printf("[Error] 无法发送错误通知: %v", sendErr)
			}
		}
	})
}

func loadProfileSource() (*agentsdk.ProfileSource, error) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		return nil, os.ErrNotExist
	}
	projectRoot := filepath.Join(filepath.Dir(thisFile), "..", "..")

	profileDir := strings.TrimSpace(os.Getenv("AGENT_PROFILE_DIR"))
	if profileDir == "" {
		profileDir = projectRoot
	} else if !filepath.IsAbs(profileDir) {
		profileDir = filepath.Join(projectRoot, profileDir)
	}

	profileName := strings.TrimSpace(os.Getenv("AGENT_PROFILE_NAME"))
	if profileName == "" {
		profileName = "history-mirror-officer-agent"
	}

	finalProfileDir := profileDir
	cleanup := func() {}
	if !sameAbsPath(profileDir, projectRoot) {
		mergedDir, mergedCleanup, err := buildMergedProfileDir(projectRoot, profileDir)
		if err != nil {
			return nil, err
		}
		finalProfileDir = mergedDir
		cleanup = mergedCleanup
	}
	defer cleanup()

	return agentsdk.BuildProfileSourceFromDir(finalProfileDir, profileName)
}

// buildMergedProfileDir 组装“共享 skills + agent 本地覆写”的临时 profile 目录。
func buildMergedProfileDir(projectRoot, profileDir string) (string, func(), error) {
	tmpDir, err := os.MkdirTemp("", "agent-profile-merged-*")
	if err != nil {
		return "", nil, fmt.Errorf("创建临时 profile 目录失败: %w", err)
	}
	cleanup := func() { _ = os.RemoveAll(tmpDir) }

	sharedSoul := filepath.Join(projectRoot, "SOUL.md")
	localSoul := filepath.Join(profileDir, "SOUL.md")
	targetSoul := filepath.Join(tmpDir, "SOUL.md")
	switch {
	case fileExists(localSoul):
		if err := copyFile(localSoul, targetSoul); err != nil {
			cleanup()
			return "", nil, fmt.Errorf("复制本地 SOUL 失败: %w", err)
		}
	case fileExists(sharedSoul):
		if err := copyFile(sharedSoul, targetSoul); err != nil {
			cleanup()
			return "", nil, fmt.Errorf("复制共享 SOUL 失败: %w", err)
		}
	default:
		cleanup()
		return "", nil, fmt.Errorf("未找到 SOUL.md（shared=%s local=%s）", sharedSoul, localSoul)
	}

	sharedSkills := filepath.Join(projectRoot, "skills")
	localSkills := filepath.Join(profileDir, "skills")
	targetSkills := filepath.Join(tmpDir, "skills")
	if err := copyDirInto(sharedSkills, targetSkills); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("复制共享 skills 失败: %w", err)
	}
	if err := copyDirInto(localSkills, targetSkills); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("复制本地 skills 覆写失败: %w", err)
	}

	return tmpDir, cleanup, nil
}

func copyDirInto(srcDir, dstDir string) error {
	info, err := os.Stat(srcDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	return filepath.Walk(srcDir, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dstDir, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

func fileExists(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func sameAbsPath(a, b string) bool {
	aa, errA := filepath.Abs(a)
	bb, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return a == b
	}
	return aa == bb
}
