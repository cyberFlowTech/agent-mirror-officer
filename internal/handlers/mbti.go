package handlers

import (
	"fmt"
	"regexp"
	"strings"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

var mbtiPattern = regexp.MustCompile(`(?i)(INFJ|INFP|INTJ|INTP|ISFJ|ISFP|ISTJ|ISTP|ENFJ|ENFP|ENTJ|ENTP|ESFJ|ESFP|ESTJ|ESTP)`)

// MBTICommand 处理 /mbti [类型] 命令。
func MBTICommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/mbti")
	if RT == nil || RT.Memory == nil {
		safeSend(bot, u.Message.Chat.ID, "记忆服务暂不可用，稍后再试。")
		return
	}

	raw := strings.TrimSpace(u.Message.Text)
	arg := strings.TrimSpace(strings.TrimPrefix(raw, "/mbti"))
	userID := getUserID(u)
	if userID == "" {
		safeSend(bot, u.Message.Chat.ID, "暂时无法识别你的用户ID，请稍后再试。")
		return
	}

	if arg == "" {
		mbti, err := RT.Memory.GetMBTI(userID)
		if err != nil || mbti == "" {
			safeSend(bot, u.Message.Chat.ID, "你还没设置 MBTI。\n可用：/mbti INTJ")
			return
		}
		safeSend(bot, u.Message.Chat.ID, fmt.Sprintf("你当前的 MBTI 是 %s。", mbti))
		return
	}

	mbti := normalizeMBTI(arg)
	if mbti == "" {
		safeSend(bot, u.Message.Chat.ID, "MBTI 格式不正确，请输入如：/mbti ENFP")
		return
	}
	if err := RT.Memory.SetMBTI(userID, mbti); err != nil {
		safeSend(bot, u.Message.Chat.ID, "保存 MBTI 失败，请稍后再试。")
		return
	}
	safeSend(bot, u.Message.Chat.ID, fmt.Sprintf("已记录你的 MBTI：%s。后续我会按这个风格给你更贴合的建议。", mbti))
}

func handleMBTIInline(bot *agentsdk.AgentAPI, u agentsdk.Update, input string) bool {
	if u.Message == nil || u.Message.Chat == nil || RT == nil || RT.Memory == nil {
		return false
	}
	text := strings.TrimSpace(input)
	if text == "" {
		return false
	}
	userID := getUserID(u)
	if userID == "" {
		return false
	}

	if mbti := normalizeMBTI(text); mbti != "" && isMBTISetIntent(text) {
		if err := RT.Memory.SetMBTI(userID, mbti); err == nil {
			safeSend(bot, u.Message.Chat.ID, fmt.Sprintf("收到，已把你的 MBTI 记为 %s。", mbti))
			return true
		}
	}

	if isMBTIQueryIntent(text) {
		mbti, err := RT.Memory.GetMBTI(userID)
		if err != nil || mbti == "" {
			safeSend(bot, u.Message.Chat.ID, "我这边还没记录你的 MBTI。你可以说“我是 INTJ”或用 /mbti INTJ 设置。")
			return true
		}
		safeSend(bot, u.Message.Chat.ID, fmt.Sprintf("你当前记录的 MBTI 是 %s。", mbti))
		return true
	}
	return false
}

func normalizeMBTI(text string) string {
	m := mbtiPattern.FindString(strings.ToUpper(strings.TrimSpace(text)))
	return strings.ToUpper(strings.TrimSpace(m))
}

func isMBTISetIntent(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	return strings.Contains(lower, "我是") ||
		strings.Contains(lower, "我的mbti") ||
		strings.HasPrefix(lower, "mbti是") ||
		strings.HasPrefix(lower, "mbti ")
}

func isMBTIQueryIntent(text string) bool {
	lower := strings.ToLower(strings.TrimSpace(text))
	if !strings.Contains(lower, "mbti") {
		return false
	}
	return strings.Contains(lower, "我") ||
		strings.Contains(lower, "我的") ||
		strings.Contains(lower, "是什么") ||
		strings.Contains(lower, "是啥")
}

