package handlers

import (
	"context"
	"log"
	"regexp"
	"strings"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"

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
	case "mirror":
		instruction := "请按历史镜像官四段式分析以下议题：" + strings.TrimSpace(query)
		handleChat(bot, u, instruction)
	case "chat":
		handleChat(bot, u, query)
	default:
		handleChat(bot, u, query)
	}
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
