package chat

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"regexp"
	"strings"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
	openai "github.com/sashabaranov/go-openai"

	"history-mirror-officer-go/internal/services/daily"
)

// toolRegistry 和 guardrails 作为 ElenaAI 的可选扩展，
// 通过 setter 注入，避免改动 NewElenaAI 的签名。
var (
	elenaToolRegistry *agentsdk.ToolRegistry
	elenaGuardrails   *agentsdk.GuardrailManager
)

// SetToolRegistry 为 ElenaAI 注入 Agent 工具注册表。
func (ai *ElenaAI) SetToolRegistry(registry *agentsdk.ToolRegistry) {
	elenaToolRegistry = registry
}

// SetGuardrails 为 ElenaAI 注入安全护栏管理器。
func (ai *ElenaAI) SetGuardrails(g *agentsdk.GuardrailManager) {
	elenaGuardrails = g
}

// 输出身份泄露兜底修复用的正则替换规则（历史镜像官）
var identityFixRules = []struct {
	pattern     *regexp.Regexp
	replacement string
}{
	{regexp.MustCompile(`我是(一个|一台|一种)?(AI|人工智能|语言模型|LLM|GPT|ChatGPT|机器人)`), "我是历史镜像官，一名决策辅助分析师"},
	{regexp.MustCompile(`我(其实|实际上|本质上)是.{0,5}(程序|软件|AI|模型)`), "我专注做历史镜像与战略类比分析"},
	{regexp.MustCompile(`作为(一个)?AI`), "作为历史镜像官"},
	{regexp.MustCompile(`我没有(真实的)?(感情|情感|意识|身体)`), "我会基于结构化方法给出可执行判断框架"},
}

// FixIdentityLeak 对输出做身份泄露的正则替换兜底，供 Runtime.RunChat 等调用。
func FixIdentityLeak(text string) string {
	result := text
	for _, rule := range identityFixRules {
		result = rule.pattern.ReplaceAllString(result, rule.replacement)
	}
	return result
}

// buildAgentSystemPrompt 构建 Agent 模式的 system prompt，与 Chat 方法保持一致的上下文注入逻辑。
func (ai *ElenaAI) buildAgentSystemPrompt(
	userName, tarotCtx, memoryCtx string,
	prefs map[string]interface{},
) string {
	systemContent := elenaSystemPrompt
	if tarotCtx != "" {
		systemContent += "\n\n" + tarotCtx
	}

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
		systemContent += "\n\n⚠️ 重要提醒：\n" + strings.Join(contextParts, "\n\n")
	}

	return systemContent
}

// BuildLLMFunc 将 ElenaAI 的 OpenAI 客户端封装为 SDK 要求的 LLMFunc，供 Runtime.RunChat 使用。
// SDK 的 LLMFunc 使用 map 格式而非 openai 包的结构体，此处做桥接转换。
func (ai *ElenaAI) BuildLLMFunc() agentsdk.LLMFunc {
	return func(messages []map[string]interface{}, tools []map[string]interface{}) (*agentsdk.LLMMessage, error) {
		// 将 map 消息转为 openai.ChatCompletionMessage
		var oaiMsgs []openai.ChatCompletionMessage
		for _, m := range messages {
			role, _ := m["role"].(string)
			content, _ := m["content"].(string)

			msg := openai.ChatCompletionMessage{Role: role, Content: content}

			// 处理 tool_call_id（tool 角色消息）
			if tcID, ok := m["tool_call_id"].(string); ok {
				msg.ToolCallID = tcID
			}

			// 处理 assistant 消息中的 tool_calls
			if rawCalls, ok := m["tool_calls"]; ok {
				if callSlice, ok := rawCalls.([]map[string]interface{}); ok {
					for _, c := range callSlice {
						id, _ := c["id"].(string)
						fnMap, _ := c["function"].(map[string]string)
						if fnMap == nil {
							// 可能是 map[string]interface{}
							if fnIface, ok := c["function"].(map[string]interface{}); ok {
								fnMap = make(map[string]string)
								fnMap["name"], _ = fnIface["name"].(string)
								fnMap["arguments"], _ = fnIface["arguments"].(string)
							}
						}
						if fnMap != nil {
							msg.ToolCalls = append(msg.ToolCalls, openai.ToolCall{
								ID:   id,
								Type: openai.ToolTypeFunction,
								Function: openai.FunctionCall{
									Name:      fnMap["name"],
									Arguments: fnMap["arguments"],
								},
							})
						}
					}
				}
			}

			oaiMsgs = append(oaiMsgs, msg)
		}

		// 将 map 格式的 tools 转为 openai.Tool
		var oaiTools []openai.Tool
		for _, t := range tools {
			raw, _ := json.Marshal(t)
			var oaiTool openai.Tool
			if err := json.Unmarshal(raw, &oaiTool); err == nil {
				oaiTools = append(oaiTools, oaiTool)
			}
		}

		req := openai.ChatCompletionRequest{
			Model:            ai.model,
			Messages:         oaiMsgs,
			Temperature:      0.8,
			MaxTokens:        800,
			TopP:             0.9,
			FrequencyPenalty: 0.4,
			PresencePenalty:  0.4,
		}
		if len(oaiTools) > 0 {
			req.Tools = oaiTools
		}

		resp, err := ai.client.CreateChatCompletion(context.Background(), req)
		if err != nil {
			return nil, fmt.Errorf("OpenAI 调用失败: %w", err)
		}
		if len(resp.Choices) == 0 {
			return nil, fmt.Errorf("OpenAI 返回空结果")
		}

		choice := resp.Choices[0].Message

		// 转为 SDK 的 LLMMessage
		llmMsg := &agentsdk.LLMMessage{
			Content: choice.Content,
		}
		for _, tc := range choice.ToolCalls {
			llmMsg.ToolCalls = append(llmMsg.ToolCalls, agentsdk.ToolCallInput{
				ID: tc.ID,
				Function: struct {
					Name      string `json:"name"`
					Arguments string `json:"arguments"`
				}{
					Name:      tc.Function.Name,
					Arguments: tc.Function.Arguments,
				},
			})
		}

		return llmMsg, nil
	}
}

// ChatAgentLoop Agent Loop 模式对话（ReAct 多步推理）。
// 使用 SDK 的 AgentLoop 实现工具调用循环；若 ToolRegistry 为 nil 或出错则降级到普通 Chat。
func (ai *ElenaAI) ChatAgentLoop(
	userMessage, userID, userName string,
	history []map[string]string,
	tarotCtx, memoryCtx string,
	prefs map[string]interface{},
) (string, error) {
	// 没有工具注册表时直接降级
	if elenaToolRegistry == nil || elenaToolRegistry.Len() == 0 {
		log.Println("⚠️ AgentLoop: 无工具注册表，降级到普通 Chat")
		return ai.Chat(userMessage, userName, history, tarotCtx, memoryCtx, prefs)
	}
	if ai.client == nil {
		return ai.Chat(userMessage, userName, history, tarotCtx, memoryCtx, prefs)
	}

	systemPrompt := ai.buildAgentSystemPrompt(userName, tarotCtx, memoryCtx, prefs)
	llmFn := ai.BuildLLMFunc()

	hooks := &agentsdk.AgentLoopHooks{
		OnToolStart: func(name string, args map[string]interface{}) {
			log.Printf("🔧 Agent 调用工具: %s | 参数: %v", name, args)
		},
		OnToolEnd: func(name string, result string, errMsg string) {
			if errMsg != "" {
				log.Printf("❌ 工具 %s 执行失败: %s", name, errMsg)
			} else {
				preview := result
				if len([]rune(preview)) > 100 {
					preview = string([]rune(preview)[:100]) + "..."
				}
				log.Printf("✅ 工具 %s 执行成功 | 结果: %s", name, preview)
			}
		},
	}

	// 将对话历史转换为 SDK 消息格式 ([]map[string]interface{})
	var historyMsgs []map[string]interface{}
	recent := history
	if len(recent) > 20 {
		recent = recent[len(recent)-20:]
	}
	for _, msg := range recent {
		role := "user"
		if msg["role"] == "assistant" {
			role = "assistant"
		}
		historyMsgs = append(historyMsgs, map[string]interface{}{
			"role":    role,
			"content": msg["content"],
		})
	}

	loop := agentsdk.NewAgentLoop(llmFn, elenaToolRegistry, systemPrompt, 5, hooks)
	// 注入护栏（NewAgentLoop 不接受 guardrails 参数，通过字段赋值）
	loop.Guardrails = elenaGuardrails

	result := loop.Run(userMessage, historyMsgs, "")

	// Run 不返回 error，通过 StoppedReason 判断状态
	if result.StoppedReason == "error" || result.FinalOutput == "" {
		log.Printf("⚠️ AgentLoop 执行异常 (reason=%s)，降级到普通 Chat", result.StoppedReason)
		return ai.Chat(userMessage, userName, history, tarotCtx, memoryCtx, prefs)
	}

	// 护栏拦截时也降级
	if result.StoppedReason == "guardrail" {
		log.Printf("⚠️ AgentLoop 被护栏拦截: %s，降级到普通 Chat", result.FinalOutput)
		return ai.Chat(userMessage, userName, history, tarotCtx, memoryCtx, prefs)
	}

	reply := strings.TrimSpace(result.FinalOutput)

	// 身份泄露兜底修复
	reply = FixIdentityLeak(reply)

	log.Printf("✅ AgentLoop 完成 | 用户: %s | 轮次: %d | 工具调用: %d | 停止原因: %s",
		userName, result.TotalTurns, result.ToolCallsCount, result.StoppedReason)

	return reply, nil
}
