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
	mode := "advisor"
	topic := prompt
	lower := strings.ToLower(prompt)
	if strings.HasPrefix(lower, "duel ") {
		mode = "duel"
		topic = strings.TrimSpace(prompt[len("duel "):])
	} else if strings.HasPrefix(lower, "roast ") {
		mode = "auditor"
		topic = strings.TrimSpace(prompt[len("roast "):])
	}

	if topic == "" {
		safeSend(bot, u.Message.Chat.ID, "请在模式后面补充议题，例如：/duel 我们先做增长还是先补稳定性？")
		return
	}
	log.Printf("[Query] chat=%s user=%s command=/mirror mode=%s query=%s", getChatID(u), getUserID(u), mode, truncateText(topic, 120))
	handleMirrorAnalysis(bot, u, topic, mode)
}

// DuelCommand 处理 /duel 命令（无空格子命令）。
func DuelCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	handleMirrorModeCommand(bot, u, "/duel", "duel")
}

// RoastCommand 处理 /roast 命令（无空格子命令）。
func RoastCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	handleMirrorModeCommand(bot, u, "/roast", "auditor")
}

func handleMirrorModeCommand(bot *agentsdk.AgentAPI, u agentsdk.Update, command string, mode string) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:"+command)
	raw := strings.TrimSpace(u.Message.Text)
	topic := strings.TrimSpace(strings.TrimPrefix(raw, command))
	if topic == "" {
		safeSend(bot, u.Message.Chat.ID, "请在命令后补充议题，例如："+command+" 我们先做增长还是先补稳定性？")
		return
	}
	log.Printf("[Query] chat=%s user=%s command=%s mode=%s query=%s", getChatID(u), getUserID(u), command, mode, truncateText(topic, 120))
	handleMirrorAnalysis(bot, u, topic, mode)
}

func drawFromPrompt(bot *agentsdk.AgentAPI, u agentsdk.Update, prompt string) bool {
	// 旧入口在历史镜像官中已废弃，统一转为镜像分析。
	if u.Message != nil && u.Message.Chat != nil {
		handleMirrorAnalysis(bot, u, strings.TrimSpace(prompt), "advisor")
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
