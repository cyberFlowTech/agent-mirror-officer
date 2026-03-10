package handlers

import (
	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

// OpenClawCommand 是 OpenClaw 相关能力的占位入口。
//
// 当前先保留骨架，不注册到命令路由中，避免未完成能力暴露给用户。
func OpenClawCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	safeSend(bot, u.Message.Chat.ID, "OpenClaw 集成骨架已创建，相关能力正在接入中。")
}
