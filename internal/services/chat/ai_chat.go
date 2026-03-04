package chat

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"runtime"
	"strings"

	"history-mirror-officer-go/internal/services/daily"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
	openai "github.com/sashabaranov/go-openai"
)

// elenaSystemPrompt 从文件加载的 Agent 人设 prompt。
var elenaSystemPrompt string

func init() {
	elenaSystemPrompt = loadElenaPrompt()
}

func loadElenaPrompt() string {
	// 运行时 prompt 统一来源：SOUL.md + skills/*/SKILL.md 正文。
	_, thisFile, _, _ := runtime.Caller(0)
	projectRoot := filepath.Join(filepath.Dir(thisFile), "..", "..", "..")
	source, err := agentsdk.BuildProfileSourceFromDir(projectRoot, "history-mirror-officer-agent")
	if err != nil {
		log.Printf("⚠️ Source 配置加载失败: %v，使用默认 prompt", err)
		return `你是历史镜像官（History Mirror Officer）。
你擅长将当前决策映射到历史相似事件，并输出四段式建议：
历史案例摘要、成败关键因素、可迁移原则、风险预警。
避免历史决定论，强调结合当前数据二次验证。`
	}
	prompt := strings.TrimSpace(agentsdk.BuildRuntimeSystemPromptFromSource(source))
	if prompt == "" {
		log.Printf("⚠️ Source prompt 为空，使用默认 prompt")
		return `你是历史镜像官，一名克制、结构化的决策辅助 Agent。`
	}
	log.Printf("✅ 成功加载历史镜像官 Source Prompt (%d 字符)", len([]rune(prompt)))
	return prompt
}

// ElenaAI Agent 对话系统。
type ElenaAI struct {
	client *openai.Client
	model  string
}

func NewElenaAI(apiKey, baseURL, model string) *ElenaAI {
	cfg := openai.DefaultConfig(apiKey)
	if baseURL != "" {
		cfg.BaseURL = baseURL
	}
	var client *openai.Client
	if apiKey != "" {
		client = openai.NewClientWithConfig(cfg)
		log.Println("✅ ElenaAI OpenAI 客户端初始化成功")
	}
	if model == "" {
		model = "gpt-4o-mini"
	}
	return &ElenaAI{client: client, model: model}
}

// Chat Agent 对话（完整的上下文注入和偏好感知）。
func (ai *ElenaAI) Chat(
	userMessage, userName string,
	history []map[string]string,
	tarotCtx, memoryCtx string,
	prefs map[string]interface{},
) (string, error) {
	if ai.client == nil {
		return "抱歉，我现在状态有些不稳定... 过一会儿再找我吧~", nil
	}

	var messages []openai.ChatCompletionMessage

	// 1. 主人设 system prompt
	systemContent := elenaSystemPrompt
	if tarotCtx != "" {
		systemContent += "\n\n" + tarotCtx
	}
	messages = append(messages, openai.ChatCompletionMessage{
		Role: openai.ChatMessageRoleSystem, Content: systemContent,
	})

	// 2. 对话历史（保留最近 20 条）
	if len(history) > 20 {
		history = history[len(history)-20:]
	}
	for _, msg := range history {
		role := openai.ChatMessageRoleUser
		if msg["role"] == "assistant" {
			role = openai.ChatMessageRoleAssistant
		}
		messages = append(messages, openai.ChatCompletionMessage{
			Role: role, Content: msg["content"],
		})
	}

	// 3. 紧贴用户消息前注入上下文（状态 + 用户档案 + 偏好）
	var contextParts []string

	dsm := daily.NewStateManager()
	contextParts = append(contextParts, dsm.FormatForAI())

	if userName != "" && userName != "朋友" {
		contextParts = append(contextParts,
			fmt.Sprintf("当前正在和你对话的用户叫「%s」，请在对话中自然地称呼对方。", userName))
	}

	if memoryCtx != "" {
		contextParts = append(contextParts,
			"以下是这位用户的个人信息（不是你自己的信息）。"+
				"当用户问关于自己的问题时（如年龄、职业、星座等），必须根据以下档案回答：\n\n"+memoryCtx)
	}

	if prefs != nil {
		var prefHints []string
		style, _ := prefs["style"].(string)
		tone, _ := prefs["tone"].(string)
		if style == "concise" {
			prefHints = append(prefHints, "这位用户偏好简洁的回复，请控制在 100 字以内，直接说重点。")
		} else if style == "detailed" {
			prefHints = append(prefHints, "这位用户喜欢详细的解读，可以展开讲解，不用担心太长。")
		}
		if tone == "casual" {
			prefHints = append(prefHints, "这位用户喜欢轻松口语化的表达，少用正式或文言风格。")
		} else if tone == "classical" {
			prefHints = append(prefHints, "这位用户喜欢专业正式的表达风格。")
		}
		if len(prefHints) > 0 {
			contextParts = append(contextParts, "回复风格偏好：\n"+strings.Join(prefHints, "\n"))
		}
	}

	if len(contextParts) > 0 {
		messages = append(messages, openai.ChatCompletionMessage{
			Role:    openai.ChatMessageRoleSystem,
			Content: "⚠️ 重要提醒：\n" + strings.Join(contextParts, "\n\n"),
		})
	}

	// 4. 当前用户消息
	messages = append(messages, openai.ChatCompletionMessage{
		Role: openai.ChatMessageRoleUser, Content: userMessage,
	})

	resp, err := ai.client.CreateChatCompletion(context.Background(), openai.ChatCompletionRequest{
		Model:            ai.model,
		Messages:         messages,
		Temperature:      0.8,
		MaxTokens:        800,
		TopP:             0.9,
		FrequencyPenalty: 0.4,
		PresencePenalty:  0.4,
	})
	if err != nil {
		log.Printf("❌ AI 对话失败: %v", err)
		return "抱歉，我刚才有点状况... 过一会儿再来找我吧~", nil
	}

	reply := strings.TrimSpace(resp.Choices[0].Message.Content)
	log.Printf("✅ AI回复成功 | 用户: %s | 字数: %d | 有记忆: %v | 有专题上下文: %v",
		userName, len([]rune(reply)), memoryCtx != "", tarotCtx != "")
	return reply, nil
}

// ChatAgentLoop 在 ai_chat_agent.go 中实现（SDK AgentLoop 版本）。
