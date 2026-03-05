package handlers

import (
	"context"
	"log"
	"regexp"
	"strings"
	"time"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"

	"history-mirror-officer-go/internal/repository/sqlite"
	"history-mirror-officer-go/internal/services/chat"
)

// HandlePrivateMessage 处理私聊消息。
func HandlePrivateMessage(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "private")
	if u.Message.From != nil && u.Message.From.IsBot {
		return
	}

	text := strings.TrimSpace(u.Message.Text)
	if consumePhotoPendingIfAny(bot, u) {
		return
	}
	if isImageMessage(u.Message) {
		caption := parsePhotoSceneFromCaption(u.Message.Caption)
		handlePhotoAnalysis(bot, u, caption, true)
		return
	}
	if consumePlayPendingIfAny(bot, u, text) {
		return
	}
	if strings.HasPrefix(text, "/") {
		return
	}
	if text == "" {
		safeSend(bot, u.Message.Chat.ID, "告诉我当前决策议题吧，我会给你历史镜像四段式建议。")
		return
	}
	if handleFunShortcut(bot, u, text) {
		return
	}

	log.Printf("[Chat] 私聊描述 user=%s text=%s", getUserID(u), truncateText(text, 60))
	handleImageIntent(bot, u, text)
}

// HandleGroupMention 处理群聊中路由到本 bot 的消息。
func HandleGroupMention(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "group")
	if u.Message.From != nil && u.Message.From.IsBot {
		return
	}

	text, addressed := normalizeGroupMentionText(bot, u.Message)
	if !addressed {
		// 协作路由场景下，未显式 @ 但已投递到本 bot 的消息也要处理。
		text = strings.TrimSpace(u.Message.Text)
	}
	if consumePlayPendingIfAny(bot, u, text) {
		return
	}
	if consumePhotoPendingIfAny(bot, u) {
		return
	}
	if isImageMessage(u.Message) {
		caption := parsePhotoSceneFromCaption(u.Message.Caption)
		handlePhotoAnalysis(bot, u, caption, true)
		return
	}

	if strings.HasPrefix(text, "/") {
		return
	}
	if text == "" {
		safeSend(bot, u.Message.Chat.ID, "在群里 @我 并描述议题，我会给出历史镜像四段式判断。")
		return
	}
	if handleFunShortcut(bot, u, text) {
		return
	}

	log.Printf("[Chat] 群聊描述 chat=%s user=%s text=%s", u.Message.Chat.ID, getUserID(u), truncateText(text, 60))
	handleImageIntent(bot, u, text)
}

func handleImageIntent(bot *agentsdk.AgentAPI, u agentsdk.Update, input string) {
	if clarifiedPrompt, handled := consumeClarifyPromptIfPending(bot, u, input); handled {
		return
	} else if clarifiedPrompt != "" {
		drawFromPrompt(bot, u, clarifiedPrompt)
		return
	}
	if handleMBTIInline(bot, u, input) {
		return
	}

	intent := "chat"
	query := strings.TrimSpace(input)

	if RT != nil && RT.Intent != nil {
		result, err := RT.Intent.Detect(input)
		if err != nil {
			log.Printf("[Intent] 识别失败，使用默认聊天: %v", err)
		} else if result != nil {
			if strings.TrimSpace(result.Intent) != "" {
				intent = strings.TrimSpace(result.Intent)
			}
			if strings.TrimSpace(result.Query) != "" {
				query = strings.TrimSpace(result.Query)
			}
		}
	}
	log.Printf("[Router] chat=%s user=%s intent=%s query=%s", getChatID(u), getUserID(u), intent, truncateText(query, 120))

	switch intent {
	case "help":
		HelpCommand(bot, u)
	case "intro":
		IntroCommand(bot, u)
	case "photo":
		handlePhotoAnalysis(bot, u, strings.TrimSpace(query), false)
	case "photoplan":
		handlePhotoPlan(bot, u, strings.TrimSpace(query))
	case "photoparams":
		handlePhotoParams(bot, u, strings.TrimSpace(query))
	case "mirror":
		handleMirrorAnalysis(bot, u, strings.TrimSpace(query), "advisor")
	case "duel":
		handleMirrorAnalysis(bot, u, strings.TrimSpace(query), "duel")
	case "roast":
		handleMirrorAnalysis(bot, u, strings.TrimSpace(query), "auditor")
	case "chat":
		handleChat(bot, u, query)
	default:
		handleChat(bot, u, query)
	}
}

func handleMirrorAnalysis(bot *agentsdk.AgentAPI, u agentsdk.Update, topic string, mode string) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	chatID := u.Message.Chat.ID
	userID := getUserID(u)
	userName := getDisplayName(u)
	topic = strings.TrimSpace(topic)
	if topic == "" {
		safeSend(bot, chatID, "请先给我一个具体议题，我再给你镜像分析。")
		return
	}
	if mode == "" {
		mode = "advisor"
	}

	instruction := "请按历史镜像官 V2 格式分析以下议题，并包含反例提醒、成功概率区间、可验证假设卡（7天）与建议下一步（MVA）：\n" + topic

	if RT == nil {
		safeSend(bot, chatID, MsgChatUnavailable)
		return
	}

	histMgr := chat.NewHistoryManager()
	history, _ := histMgr.GetHistory(userID, 20)
	reply, err := RT.RunChat(instruction, userID, userName, history)
	if err != nil {
		log.Printf("[Mirror] RunChat 失败 user=%s: %v", userID, err)
		safeSend(bot, chatID, MsgChatUnavailable)
		return
	}
	if missing := ValidateMirrorV2Output(reply); len(missing) > 0 {
		log.Printf("[Mirror] 命中 V2 契约缺失，尝试补全 chat=%s user=%s missing=%v", chatID, userID, missing)
		repairInstruction := buildMirrorRepairInstruction(topic, reply, missing)
		repaired, repairErr := RT.RunChat(repairInstruction, userID, userName, history)
		if repairErr != nil {
			log.Printf("[Mirror] 契约补全失败，使用原始回复 chat=%s user=%s: %v", chatID, userID, repairErr)
		} else if strings.TrimSpace(repaired) != "" {
			reply = repaired
		}
	}

	safeSend(bot, chatID, reply)
	log.Printf("[Result] chat=%s user=%s intent=mirror mode=%s reply=%s", chatID, userID, mode, truncateText(reply, 120))

	_ = histMgr.AddMessage(userID, "user", instruction)
	_ = histMgr.AddMessage(userID, "assistant", reply)

	entry := sqlite.DecisionJournalEntry{
		GroupID:        chatID,
		Topic:          topic,
		Mode:           mode,
		Recommendation: reply,
		MVA:            extractMirrorField(reply, "建议下一步（MVA）", "建议下一步(MVA)", "建议下一步", "MVA"),
		CounterExample: extractMirrorField(reply, "反例提醒", "反例"),
		SuccessRange:   extractMirrorField(reply, "成功概率区间", "概率区间"),
		Confidence:     extractMirrorField(reply, "类比置信度", "置信度"),
		Owner:          userName,
		DueAt:          time.Now().Add(7 * 24 * time.Hour).Format("2006-01-02 15:04:05"),
		Status:         "pending",
	}
	if entry.MVA == "" {
		entry.MVA = "待补充"
	}
	if err := sqlite.NewDecisionJournalRepo(nil).Create(entry); err != nil {
		log.Printf("[Mirror] 写入 decision_journal 失败 chat=%s user=%s: %v", chatID, userID, err)
	}
}

func extractMirrorField(text string, labels ...string) string {
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		raw := strings.TrimSpace(line)
		if raw == "" {
			continue
		}
		for _, label := range labels {
			if !strings.Contains(raw, label) {
				continue
			}
			v := strings.TrimSpace(strings.Replace(raw, label, "", 1))
			v = strings.TrimLeft(v, "：: -")
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// handleChat 聊天分支：SDK AgentLoop + HistoryManager 写回历史。
func handleChat(bot *agentsdk.AgentAPI, u agentsdk.Update, userMessage string) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	chatID := u.Message.Chat.ID
	userID := getUserID(u)
	userName := getDisplayName(u)

	if runtime := getAutoConversationRuntime(); runtime != nil {
		autoUpdate := u
		if autoUpdate.Message != nil {
			msgCopy := *autoUpdate.Message
			msgCopy.Text = strings.TrimSpace(userMessage)
			msgCopy.Entities = nil
			autoUpdate.Message = &msgCopy
		}
		result, err := runtime.HandlePrivateMessage(context.Background(), bot, autoUpdate)
		if err != nil {
			log.Printf("[Chat] AutoConversation 失败，回退到旧链路 user=%s: %v", userID, err)
		} else if result != nil {
			return
		}
	}

	if RT == nil {
		safeSend(bot, chatID, MsgChatUnavailable)
		return
	}

	histMgr := chat.NewHistoryManager()
	history, _ := histMgr.GetHistory(userID, 20)

	reply, err := RT.RunChat(userMessage, userID, userName, history)
	if err != nil {
		log.Printf("[Chat] RunChat 失败 user=%s: %v", userID, err)
		safeSend(bot, chatID, MsgChatUnavailable)
		return
	}

	safeSend(bot, chatID, reply)
	log.Printf("[Result] chat=%s user=%s intent=chat reply=%s", chatID, userID, truncateText(reply, 120))
	_ = histMgr.AddMessage(userID, "user", userMessage)
	_ = histMgr.AddMessage(userID, "assistant", reply)
}

// IntroCommand 处理 /intro，自我介绍。
func IntroCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/intro")
	text := "我是历史镜像官（History Mirror Officer）。\n\n" +
		"我专注把当前议题映射到相似历史事件，并输出四段式决策建议。\n\n" +
		"你只要告诉我问题、阶段和约束，我就能给出可迁移原则与风险预警。"
	safeSend(bot, u.Message.Chat.ID, text)
}

func normalizeGroupMentionText(bot *agentsdk.AgentAPI, msg *agentsdk.Message) (string, bool) {
	if msg == nil {
		return "", false
	}
	text := strings.TrimSpace(msg.Text)
	if text == "" {
		return "", false
	}

	addressed := false

	if bot != nil {
		if bot.Self.ID != "" && msg.ReplyToMessage != nil && msg.ReplyToMessage.From != nil && msg.ReplyToMessage.From.ID == bot.Self.ID {
			addressed = true
		}

		if bot.Self.UserName != "" {
			mention := "@" + bot.Self.UserName
			if strings.Contains(strings.ToLower(text), strings.ToLower(mention)) {
				addressed = true
			}
			text = removeTokenIgnoreCase(text, mention)
		}

		if bot.Self.FirstName != "" {
			mention := "@" + bot.Self.FirstName
			if strings.Contains(text, mention) {
				addressed = true
			}
			text = strings.ReplaceAll(text, mention, "")
		}

		for _, entity := range msg.Entities {
			if bot.Self.ID != "" && entity.Type == "text_mention" && entity.User != nil && entity.User.ID == bot.Self.ID {
				addressed = true
				break
			}
		}
	}

	return strings.TrimSpace(text), addressed
}

func removeTokenIgnoreCase(text, token string) string {
	if token == "" {
		return text
	}
	re := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(token))
	return re.ReplaceAllString(text, "")
}
