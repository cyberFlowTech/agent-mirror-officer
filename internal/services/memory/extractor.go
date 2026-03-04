package memory

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"

	openai "github.com/sashabaranov/go-openai"
)

const extractionModel = "gpt-3.5-turbo"

const memoryExtractionPrompt = `你是一个信息提取专家。请从以下对话中提取【用户】的关键信息。

【最高优先级规则】
1. 只提取【用户】自己说的关于自己的信息。用户的消息标记为"用户:"。
2. 【绝对禁止】把 Elena（AI助手）说的关于她自己的信息当成用户的信息！
   - Elena 说"我住在上海" → 这是 Elena 的信息，不是用户的，忽略！
   - Elena 说"我在浙江大学读书" → 这是 Elena 的信息，不是用户的，忽略！
   - Elena 说"我是心理咨询师" → 这是 Elena 的信息，不是用户的，忽略！
   - Elena 说"我经历了感情转折" → 这是 Elena 的信息，不是用户的，忽略！
3. 只有当【用户】说"我住在北京""我18岁""我是学生"时，才提取对应信息。
4. 不要推测或编造。如果某个字段没有用户自己说的信息，保持为空/null。

分析对话，提取以下信息（JSON格式）：

{
  "basic_info": {
    "age": null,
    "gender": null,
    "location": null,
    "occupation": null,
    "school": null,
    "major": null
  },
  "personality": {
    "traits": [],
    "values": [],
    "communication_style": ""
  },
  "life_context": {
    "relationships": {
      "romantic": "",
      "family": "",
      "friends": ""
    },
    "concerns": [],
    "goals": [],
    "recent_events": [],
    "experiences": []
  },
  "interests": [],
  "conversation_summary": ""
}

字段说明：
- basic_info: age=年龄(数字), gender=性别, location=居住地, occupation=职业, school=学校, major=专业
- personality: traits=性格特点, values=价值观, communication_style=沟通风格
- life_context: relationships(romantic=感情状态, family=家庭情况, friends=朋友关系), concerns=当前困扰(最多3个), goals=目标愿望(最多3个), recent_events=近期重要事件(最多2个), experiences=用户提到的具体经历和去过的地方(最多5个)
- interests=兴趣爱好
- conversation_summary=用一句话总结这个用户的特点(50字以内)

【特别注意】用户提到的任何具体经历（去过哪里、做过什么、学过什么、尝试过什么），一定要提取到 experiences 字段中。

【对话内容】
%s

【当前已有的用户信息】
%s

请输出JSON格式的提取结果。只输出JSON，不要其他文字。`

// MemoryExtractor 使用 LLM 从对话中提取用户关键信息。
type MemoryExtractor struct {
	client *openai.Client
}

func NewMemoryExtractor(apiKey, baseURL string) *MemoryExtractor {
	cfg := openai.DefaultConfig(apiKey)
	if baseURL != "" {
		cfg.BaseURL = baseURL
	}
	var client *openai.Client
	if apiKey != "" {
		client = openai.NewClientWithConfig(cfg)
		log.Println("✅ 记忆提取器 OpenAI 客户端初始化成功")
	}
	return &MemoryExtractor{client: client}
}

func (e *MemoryExtractor) ExtractFromConversations(
	conversations []map[string]string,
	currentMemory map[string]interface{},
) (map[string]interface{}, error) {
	if e.client == nil {
		log.Println("⚠️ OpenAI 客户端未初始化，跳过记忆提取")
		return map[string]interface{}{}, nil
	}
	if len(conversations) == 0 {
		return map[string]interface{}{}, nil
	}

	convText := formatConversations(conversations)
	memText := formatCurrentMemory(currentMemory)
	prompt := fmt.Sprintf(memoryExtractionPrompt, convText, memText)

	resp, err := e.client.CreateChatCompletion(context.Background(), openai.ChatCompletionRequest{
		Model: extractionModel,
		Messages: []openai.ChatCompletionMessage{
			{
				Role: openai.ChatMessageRoleSystem,
				Content: "你是一个信息提取专家，输出标准JSON格式。\n" +
					"你的任务是从对话中提取【用户】自己的个人信息。\n" +
					"对话中有两个角色：'用户'是你要提取信息的人，'Elena'是AI助手。\n" +
					"【关键】Elena说的关于她自己的任何信息（职业、学校、居住地、经历等），绝对不能当作用户的信息！",
			},
			{Role: openai.ChatMessageRoleUser, Content: prompt},
		},
		Temperature: 0.1,
		MaxTokens:   1000,
	})
	if err != nil {
		return nil, fmt.Errorf("记忆提取 LLM 调用失败: %w", err)
	}

	resultText := strings.TrimSpace(resp.Choices[0].Message.Content)

	// 提取 JSON（可能包含在代码块中）
	if idx := strings.Index(resultText, "```json"); idx >= 0 {
		resultText = resultText[idx+7:]
		if end := strings.Index(resultText, "```"); end >= 0 {
			resultText = resultText[:end]
		}
	} else if idx := strings.Index(resultText, "```"); idx >= 0 {
		resultText = resultText[idx+3:]
		if end := strings.Index(resultText, "```"); end >= 0 {
			resultText = resultText[:end]
		}
	}
	resultText = strings.TrimSpace(resultText)

	var extracted map[string]interface{}
	if err := json.Unmarshal([]byte(resultText), &extracted); err != nil {
		log.Printf("❌ 记忆提取结果解析失败: %v | 原始: %s", err, truncate(resultText, 200))
		return map[string]interface{}{}, nil
	}

	log.Printf("✅ 记忆提取成功 | 对话数: %d", len(conversations))
	return extracted, nil
}

func formatConversations(conversations []map[string]string) string {
	var sb strings.Builder
	for i, msg := range conversations {
		role := "用户"
		if msg["role"] != "user" {
			role = "Elena"
		}
		fmt.Fprintf(&sb, "%d. %s: %s\n", i+1, role, msg["content"])
	}
	return sb.String()
}

func formatCurrentMemory(memory map[string]interface{}) string {
	if memory == nil || mapInt(memory, "conversation_count") == 0 {
		return "（无）"
	}
	var sb strings.Builder

	if basic := mapMap(memory, "basic_info"); len(basic) > 0 {
		raw, _ := json.Marshal(basic)
		fmt.Fprintf(&sb, "基本信息: %s\n", raw)
	}
	if personality := mapMap(memory, "personality"); len(personality) > 0 {
		raw, _ := json.Marshal(personality)
		fmt.Fprintf(&sb, "性格: %s\n", raw)
	}
	if life := mapMap(memory, "life_context"); len(life) > 0 {
		raw, _ := json.Marshal(life)
		fmt.Fprintf(&sb, "生活背景: %s\n", raw)
	}
	if interests := mapStrSlice(memory, "interests"); len(interests) > 0 {
		fmt.Fprintf(&sb, "兴趣: %s\n", strings.Join(interests, ", "))
	}
	if summary := mapStr(memory, "conversation_summary"); summary != "" {
		fmt.Fprintf(&sb, "总结: %s\n", summary)
	}

	if sb.Len() == 0 {
		return "（无）"
	}
	return sb.String()
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
