package handlers

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"history-mirror-officer-go/internal/config"
	"history-mirror-officer-go/internal/services"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

// Cfg 全局配置，由 bootstrap 初始化时设置
var Cfg *config.Config

// RT 全局服务运行时，由 bootstrap 初始化时设置
var RT *services.Runtime

// 统一错误/限流话术（真人风格）
var (
	MsgDrawPromptTooShort   = "议题信息有点少，补充目标、阶段或约束中的任意两项会更准确。"
	MsgDrawEngineUnavailable = "我现在还没连上分析引擎，稍后再试一次～"
	MsgQuotaCheckFailed    = "我刚刚检查额度时出了点小问题，麻烦再试一次～"
	MsgQuotaExhausted      = "今天的免费分析次数已用完，可以稍后再来～"
	MsgDrawFailed          = "这次分析没成功，你可以换个更具体的议题再试。"
	MsgDrawSendFailed      = "分析结果生成了，但发送失败，稍后再试一下～"
	MsgDrawNoResult        = "这次没返回可用内容，换个描述再试一次。"
	MsgGenericError        = "刚刚出了点小状况 😅 稍后再试，或者换个描述试试～"
	MsgChatUnavailable     = "我这边暂时有点卡顿，稍后再聊～"
)

// StartCommand 处理 /start，发送历史镜像官欢迎消息
func StartCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/start")
	name := getDisplayName(u)
	text := fmt.Sprintf(
		"你好 %s，我是历史镜像官。\n\n"+
			"我会把当前议题映射到相似历史事件，并给出四段式决策建议。\n\n"+
			"你可以直接描述问题，或使用 /mirror 开始。\n\n"+
			"例子：/mirror 我们要不要在 6 个月内从工具产品转平台？团队 8 人，现金流紧张。", name)
	safeSend(bot, u.Message.Chat.ID, text)
}

// HelpCommand 处理 /help，发送帮助信息
func HelpCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/help")
	price := "0.1"
	freeDaily := 300
	if Cfg != nil {
		price = formatPrice(Cfg.PriceAIChat)
		freeDaily = Cfg.FreeChatDaily
	}

	text := "我现在是单技能模式：历史镜像分析。\n\n" +
		"使用方式：\n" +
		"1) 直接发送描述，例如：\n" +
		"   「我们该先做增长还是先补产品稳定性？窗口期 4 个月，团队 7 人」\n" +
		"2) 或者命令方式：\n" +
		"   /mirror 我们是否应从单点工具升级为平台？\n\n" +
		"   /photo 夜景人像，人物偏暗、背景高光过曝\n" +
		"   /photo （群聊建议：先触发，再回复机器人提示发图）\n\n" +
		"   /photoplan 咖啡店人像，风格干净，30分钟内出片\n\n" +
		"   /photoparams 夜景街拍，手机主摄，主体在走动\n\n" +
		"   /photo_url <图片链接> [说明] — 群聊直接用链接分析照片\n\n" +
		"   （也可以直接发照片，我会先看图再给建议）\n\n" +
		"   /duel 我们先做增长还是先补稳定性？\n" +
		"   /roast 我们计划全量重构，帮我找盲点\n\n" +
		"人格命令：\n" +
		"   /mbti            查看我的人格风格（MBTI）\n\n" +
		"复盘命令：\n" +
		"   /review <记录ID> 达标|未达标|止损 [备注]\n\n" +
		"我会返回四段式建议：历史案例摘要、成败关键因素、可迁移原则、风险预警。\n\n" +
		"互动命令（决策辅助）：\n" +
		"  /snapshot  10 秒快照\n" +
		"  /devil     反方视角\n" +
		"  /crossroad A/B 对比\n" +
		"  /failsafe  止损优先\n" +
		"  /radar     决策盲点雷达\n" +
		"  /tempo     决策节奏器\n" +
		"  /wager     赔率声明\n" +
		"  /easter    历史彩蛋\n" +
		"  /event     历史事件卡\n" +
		"  /challenge 决策挑战题\n\n" +
		fmt.Sprintf("每日免费分析额度：%d 次；超额后单次约 %s USDT。\n", freeDaily, price)

	chatType := u.Message.Chat.Type
	if chatType == "group" || chatType == "supergroup" {
		text += "\n在群里 @我 或 @历史镜像官 并附上议题，我会给出一屏内判断框架。\n"
	}
	text += "\n— 历史镜像官（History Mirror Officer）"

	safeSend(bot, u.Message.Chat.ID, text)
}

// getDisplayName 获取用户显示名，优先级：FirstName > Username > LastName > "朋友"
func getDisplayName(u agentsdk.Update) string {
	var user *agentsdk.User
	if u.Message != nil {
		user = u.Message.From
	} else if u.CallbackQuery != nil {
		user = u.CallbackQuery.From
	}
	if user == nil {
		return "朋友"
	}
	if user.FirstName != "" {
		return user.FirstName
	}
	if user.UserName != "" {
		return user.UserName
	}
	if user.LastName != "" {
		return user.LastName
	}
	return "朋友"
}

// getUserID 从 Update 中提取用户 ID
func getUserID(u agentsdk.Update) string {
	if u.Message != nil && u.Message.From != nil {
		return u.Message.From.ID
	}
	if u.CallbackQuery != nil && u.CallbackQuery.From != nil {
		return u.CallbackQuery.From.ID
	}
	return ""
}

// getChatID 从 Update 中提取 Chat ID
func getChatID(u agentsdk.Update) string {
	if u.Message != nil && u.Message.Chat != nil {
		return u.Message.Chat.ID
	}
	if u.CallbackQuery != nil && u.CallbackQuery.Message != nil && u.CallbackQuery.Message.Chat != nil {
		return u.CallbackQuery.Message.Chat.ID
	}
	return ""
}

// safeSend 安全发送消息，支持可选的键盘 markup
func safeSend(bot *agentsdk.AgentAPI, chatID string, text string, markup ...interface{}) {
	msg := agentsdk.NewMessage(chatID, text)
	if len(markup) > 0 && markup[0] != nil {
		msg.ReplyMarkup = markup[0]
	}
	if _, err := bot.Send(msg); err != nil {
		log.Printf("[safeSend] 发送消息失败 chatID=%s: %v", chatID, err)
		return
	}
	log.Printf("[Response] chat=%s text=%s", chatID, truncateText(text, 120))
}

func formatPrice(v float64) string {
	if v == float64(int(v)) {
		return strconv.Itoa(int(v))
	}
	return strconv.FormatFloat(v, 'f', 1, 64)
}

func logClientRequest(u agentsdk.Update, source string) {
	if u.Message != nil {
		chatID := getChatID(u)
		userID := getUserID(u)
		msgText := strings.TrimSpace(u.Message.Text)
		log.Printf(
			"[Request] source=%s chat=%s user=%s type=message text=%s",
			source,
			chatID,
			userID,
			truncateText(msgText, 120),
		)
		return
	}
	if u.CallbackQuery != nil {
		chatID := getChatID(u)
		userID := getUserID(u)
		data := strings.TrimSpace(u.CallbackQuery.Data)
		log.Printf(
			"[Request] source=%s chat=%s user=%s type=callback data=%s",
			source,
			chatID,
			userID,
			truncateText(data, 120),
		)
	}
}
