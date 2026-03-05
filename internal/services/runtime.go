package services

import (
	"log"
	"strings"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"

	"history-mirror-officer-go/internal/config"
	"history-mirror-officer-go/internal/services/chat"
	"history-mirror-officer-go/internal/services/image"
	"history-mirror-officer-go/internal/services/intent"
	"history-mirror-officer-go/internal/services/memory"
	"history-mirror-officer-go/internal/services/quota"
)

type Runtime struct {
	Intent *intent.Router
	Quota  *quota.Manager
	Image  *image.Generator

	// 聊天分支：SDK AgentLoop，用户只定义 SOUL + skills，不手写 chat 逻辑
	ChatPrompt  string
	ChatLLMFunc agentsdk.LLMFunc
	Memory      *memory.UserMemoryManager
}

func NewRuntime(cfg *config.Config) *Runtime {
	return &Runtime{
		Intent: intent.NewRouter(cfg.OpenAIAPIKey, cfg.OpenAIBaseURL),
		Quota:  quota.NewManager(cfg),
		Image: image.NewGenerator(image.Config{
			APIKey:         cfg.OpenAIAPIKey,
			BaseURL:        cfg.OpenAIBaseURL,
			Model:          cfg.OpenAIImageModel,
			Size:           cfg.OpenAIImageSize,
			Quality:        cfg.OpenAIImageQuality,
			Style:          cfg.OpenAIImageStyle,
			StylePrompt:    cfg.LegacyStylePrompt,
			ResponseFormat: cfg.OpenAIImageResponseFormat,
		}),
	}
}

// SetChatRunner 设置聊天分支：prompt 来自 SOUL+skills，llmFn 用于 SDK AgentLoop。
func (rt *Runtime) SetChatRunner(prompt string, llmFn agentsdk.LLMFunc) {
	rt.ChatPrompt = prompt
	rt.ChatLLMFunc = llmFn
}

// SetMemory 设置用户记忆服务，RunChat 时会注入档案到 prompt。
func (rt *Runtime) SetMemory(m *memory.UserMemoryManager) {
	rt.Memory = m
}

// RunChat 用 SDK AgentLoop 跑一轮对话（无工具），返回回复；含 memory 注入与身份兜底。
func (rt *Runtime) RunChat(userMessage, userID, userName string, history []map[string]string) (string, error) {
	if rt.ChatPrompt == "" || rt.ChatLLMFunc == nil {
		log.Println("⚠️ RunChat: 未配置 ChatPrompt 或 ChatLLMFunc，返回兜底文案")
		return "我这边暂时有点卡顿，稍后再聊～", nil
	}

	effectivePrompt := rt.ChatPrompt

	if userName != "" && userName != "朋友" {
		effectivePrompt += "\n\n当前正在和你对话的用户叫「" + userName + "」，请在对话中自然地称呼对方。"
	}

	if rt.Memory != nil {
		mem, err := rt.Memory.GetUserMemory(userID)
		if err == nil {
			formatted := rt.Memory.FormatMemoryForAI(mem)
			if formatted != "" {
				effectivePrompt += "\n\n以下是这位用户的个人信息（不是你自己的信息），可在对话中自然引用：\n\n" + formatted
			}
			if mbti := rt.Memory.MBTIFromMemory(mem); mbti != "" {
				if style := memory.MBTIStyleHint(mbti); style != "" {
					effectivePrompt += "\n\n用户 MBTI：" + mbti + "。请按以下沟通偏好调整表达：\n" + style
				}
			}
		}
	}

	var historyMsgs []map[string]interface{}
	for _, msg := range history {
		role := "user"
		if msg["role"] == "assistant" {
			role = "assistant"
		}
		historyMsgs = append(historyMsgs, map[string]interface{}{
			"role":    role,
			"content": msg["content"],
		})
	}

	loop := agentsdk.NewAgentLoop(rt.ChatLLMFunc, agentsdk.NewToolRegistry(), effectivePrompt, 5, nil)
	result := loop.Run(userMessage, historyMsgs, "")

	reply := strings.TrimSpace(result.FinalOutput)
	if reply == "" {
		reply = "我这边没想好怎么回，你再说一句呗～"
	}
	reply = chat.FixIdentityLeak(reply)
	return reply, nil
}
