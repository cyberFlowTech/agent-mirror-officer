package chat

import agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"

// ToolDeps 保留扩展位：当前单技能版本不依赖 Agent 工具链。
type ToolDeps struct{}

// BuildToolRegistry 单技能版本返回空工具注册表，避免旧塔罗工具被加载。
func BuildToolRegistry(deps *ToolDeps) *agentsdk.ToolRegistry {
	return agentsdk.NewToolRegistry()
}
