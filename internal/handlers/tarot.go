package handlers

import (
	"log"
	"strings"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

// MirrorCommand 处理 /mirror 命令（历史镜像四段式分析）。
func MirrorCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/mirror")

	raw := strings.TrimSpace(u.Message.Text)
	prompt := strings.TrimSpace(strings.TrimPrefix(raw, "/mirror"))
	if prompt == "" {
		safeSend(bot, u.Message.Chat.ID, "请给我一个当前决策议题。\n\n示例：/mirror 我们要不要在 6 个月内从工具产品转平台？团队 8 人，现金流紧张。")
		return
	}
	log.Printf("[Query] chat=%s user=%s command=/mirror query=%s", getChatID(u), getUserID(u), truncateText(prompt, 120))

	instruction := "请按历史镜像官的四段式格式给出简洁决策建议：\n" +
		"1) 历史案例摘要\n2) 成败关键因素\n3) 可迁移原则\n4) 风险预警\n" +
		"最后补充：建议下一步（MVA）与类比置信度。\n\n" +
		"当前议题：" + prompt
	handleChat(bot, u, instruction)
}

func drawFromPrompt(bot *agentsdk.AgentAPI, u agentsdk.Update, prompt string) bool {
	// 旧入口在历史镜像官中已废弃，统一转为镜像分析。
	if u.Message != nil && u.Message.Chat != nil {
		instruction := "请按历史镜像官四段式分析以下议题：" + strings.TrimSpace(prompt)
		handleChat(bot, u, instruction)
		return true
	}
	return false
}

func truncateText(s string, maxLen int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= maxLen {
		return string(r)
	}
	return string(r[:maxLen]) + "..."
}
