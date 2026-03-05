package handlers

import (
	"fmt"
	"regexp"
	"strings"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
	"history-mirror-officer-go/internal/services/memory"
)

var mbtiPattern = regexp.MustCompile(`(?i)(INFJ|INFP|INTJ|INTP|ISFJ|ISFP|ISTJ|ISTP|ENFJ|ENFP|ENTJ|ENTP|ESFJ|ESFP|ESTJ|ESTP)`)

// MBTICommand 处理 /mbti [类型] 命令。
func MBTICommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/mbti")
	raw := strings.TrimSpace(u.Message.Text)
	arg := strings.TrimSpace(strings.TrimPrefix(raw, "/mbti"))
	defaultMBTI := memory.DefaultPersonaMBTI()
	if arg == "" {
		safeSend(bot, u.Message.Chat.ID, fmt.Sprintf("当前机器人固定 MBTI 为 %s（全局统一，对所有用户一致）。", defaultMBTI))
		return
	}
	safeSend(bot, u.Message.Chat.ID, fmt.Sprintf("当前为固定人格模式：MBTI 已锁定为 %s，不按用户单独设置。", defaultMBTI))
}

func handleMBTIInline(bot *agentsdk.AgentAPI, u agentsdk.Update, input string) bool {
	if u.Message == nil || u.Message.Chat == nil {
		return false
	}
	text := strings.TrimSpace(input)
	if text == "" {
		return false
	}
	defaultMBTI := memory.DefaultPersonaMBTI()
	if mbti := normalizeMBTI(text); mbti != "" && isMBTISetIntent(text) {
		safeSend(bot, u.Message.Chat.ID, fmt.Sprintf("当前为固定人格模式：MBTI 统一为 %s，不按用户单独设置。", defaultMBTI))
		return true
	}

	if isMBTIQueryIntent(text) {
		safeSend(bot, u.Message.Chat.ID, fmt.Sprintf("当前机器人固定 MBTI 是 %s（全局统一）。", defaultMBTI))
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
