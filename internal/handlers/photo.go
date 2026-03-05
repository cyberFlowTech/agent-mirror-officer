package handlers

import (
	"context"
	"log"
	"strings"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
	openai "github.com/sashabaranov/go-openai"

	"history-mirror-officer-go/internal/services/chat"
)

// PhotoCommand 处理 /photo [场景说明] 命令。
func PhotoCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/photo")
	raw := strings.TrimSpace(u.Message.Text)
	prompt := strings.TrimSpace(strings.TrimPrefix(raw, "/photo"))

	if strings.TrimSpace(prompt) == "" {
		safeSend(bot, u.Message.Chat.ID, "给我一句场景说明，我来做摄影分析。\n例如：/photo 夜景人像，人物偏暗、背景高光过曝。")
		return
	}
	handlePhotoAnalysis(bot, u, prompt, false)
}

// PhotoPlanCommand 处理 /photoplan [拍摄目标] 命令。
func PhotoPlanCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/photoplan")
	raw := strings.TrimSpace(u.Message.Text)
	prompt := strings.TrimSpace(strings.TrimPrefix(raw, "/photoplan"))
	if prompt == "" {
		safeSend(bot, u.Message.Chat.ID, "把目标和场景给我，我给你一版可执行拍摄计划。\n例如：/photoplan 咖啡店人像，风格干净，30分钟内出片。")
		return
	}
	handlePhotoPlan(bot, u, prompt)
}

// PhotoParamsCommand 处理 /photoparams [场景说明] 命令。
func PhotoParamsCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/photoparams")
	raw := strings.TrimSpace(u.Message.Text)
	prompt := strings.TrimSpace(strings.TrimPrefix(raw, "/photoparams"))
	if prompt == "" {
		safeSend(bot, u.Message.Chat.ID, "给我场景和器材，我给你一套起拍参数。\n例如：/photoparams 夜景街拍，手机主摄，主体在走动。")
		return
	}
	handlePhotoParams(bot, u, prompt)
}

func handlePhotoAnalysis(bot *agentsdk.AgentAPI, u agentsdk.Update, scene string, hasPhoto bool) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	chatID := u.Message.Chat.ID
	userID := getUserID(u)
	userName := getDisplayName(u)
	scene = strings.TrimSpace(scene)
	if scene == "" && !hasPhoto {
		safeSend(bot, chatID, "请补充场景、拍摄目标和你觉得不满意的点，我再给你可执行建议。")
		return
	}
	if scene == "" {
		scene = "用户未提供额外场景说明，请先基于图像本身给判断，再给需要补充的信息。"
	}
	if RT == nil {
		safeSend(bot, chatID, MsgChatUnavailable)
		return
	}

	if hasPhoto {
		if reply, ok := runPhotoVisionAnalysis(bot, u, scene, userID); ok {
			safeSend(bot, chatID, reply)
			return
		}
	}

	instruction := "你是摄影分析教练。请根据用户提供的拍摄信息，输出：\n" +
		"1) 一句话总评\n2) 关键问题（2-3条）\n3) 改进建议（3-5条）\n4) 下次拍摄参数建议\n" +
		"最后补充：建议下一步（MVA）与预期提升。\n" +
		"语气要克制、结构化、可执行。"
	if hasPhoto {
		instruction += "\n用户本次有上传照片（若缺少EXIF，请基于场景描述给建议并说明参数置信度）。"
	}
	instruction += "\n\n场景信息：" + scene

	histMgr := chat.NewHistoryManager()
	history, _ := histMgr.GetHistory(userID, 20)
	reply, err := RT.RunChat(instruction, userID, userName, history)
	if err != nil {
		log.Printf("[Photo] RunChat 失败 user=%s: %v", userID, err)
		safeSend(bot, chatID, MsgChatUnavailable)
		return
	}

	safeSend(bot, chatID, reply)
	_ = histMgr.AddMessage(userID, "user", instruction)
	_ = histMgr.AddMessage(userID, "assistant", reply)
}

func handlePhotoPlan(bot *agentsdk.AgentAPI, u agentsdk.Update, topic string) {
	instruction := "你是摄影执行教练。根据用户目标输出一版 30-60 分钟可执行拍摄计划。\n" +
		"输出结构：\n1) 拍摄目标拆解（主体、氛围、交付）\n2) 机位与构图清单（3-5条）\n3) 现场流程（开拍前5分钟/拍摄中/收尾）\n4) 失败预案（光线、抖动、主体不配合）\n5) 最小可行成果（MVA，必须当天可完成）\n" +
		"语气克制，直接可执行。\n\n用户目标：" + strings.TrimSpace(topic)
	runPhotoTextTask(bot, u, instruction)
}

func handlePhotoParams(bot *agentsdk.AgentAPI, u agentsdk.Update, topic string) {
	instruction := "你是摄影参数顾问。根据场景给出可直接起拍的参数建议。\n" +
		"输出结构：\n1) 推荐参数（快门/光圈/ISO/焦段或等效焦距）\n2) 为什么这样设（不超过3条）\n3) 三档备选（保守/标准/激进）\n4) 常见翻车点与补救动作\n5) 一句执行口令（现场可复述）\n" +
		"如果用户是手机拍摄，也要给手机可执行版本。\n\n场景：" + strings.TrimSpace(topic)
	runPhotoTextTask(bot, u, instruction)
}

func runPhotoTextTask(bot *agentsdk.AgentAPI, u agentsdk.Update, instruction string) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	chatID := u.Message.Chat.ID
	userID := getUserID(u)
	userName := getDisplayName(u)
	if RT == nil {
		safeSend(bot, chatID, MsgChatUnavailable)
		return
	}

	histMgr := chat.NewHistoryManager()
	history, _ := histMgr.GetHistory(userID, 20)
	reply, err := RT.RunChat(instruction, userID, userName, history)
	if err != nil {
		log.Printf("[Photo] RunChat 失败 user=%s: %v", userID, err)
		safeSend(bot, chatID, MsgChatUnavailable)
		return
	}
	safeSend(bot, chatID, reply)
	_ = histMgr.AddMessage(userID, "user", instruction)
	_ = histMgr.AddMessage(userID, "assistant", reply)
}

func runPhotoVisionAnalysis(bot *agentsdk.AgentAPI, u agentsdk.Update, scene, userID string) (string, bool) {
	if bot == nil || u.Message == nil || len(u.Message.Photo) == 0 || Cfg == nil {
		return "", false
	}
	if strings.TrimSpace(Cfg.OpenAIAPIKey) == "" {
		return "", false
	}

	photo := u.Message.Photo[len(u.Message.Photo)-1]
	fileID := strings.TrimSpace(photo.FileID)
	if fileID == "" {
		return "", false
	}
	imageURL, err := bot.GetFileDirectURL(fileID)
	if err != nil || strings.TrimSpace(imageURL) == "" {
		log.Printf("[Photo] 获取图片直链失败: %v", err)
		return "", false
	}

	clientCfg := openai.DefaultConfig(strings.TrimSpace(Cfg.OpenAIAPIKey))
	if strings.TrimSpace(Cfg.OpenAIBaseURL) != "" {
		clientCfg.BaseURL = strings.TrimSpace(Cfg.OpenAIBaseURL)
	}
	client := openai.NewClientWithConfig(clientCfg)
	model := strings.TrimSpace(Cfg.OpenAIModel)
	if model == "" {
		model = "gpt-4o-mini"
	}

	systemPrompt := "你是摄影分析教练。请先看图，再结合用户补充信息，输出：\n" +
		"1) 一句话总评\n2) 关键问题（2-3条）\n3) 改进建议（3-5条）\n4) 下次拍摄参数建议\n" +
		"最后补充：建议下一步（MVA）与预期提升。\n" +
		"风格：克制、结构化、可执行。"
	userText := "用户补充信息：" + scene

	req := openai.ChatCompletionRequest{
		Model: model,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: systemPrompt,
			},
			{
				Role: openai.ChatMessageRoleUser,
				MultiContent: []openai.ChatMessagePart{
					{
						Type: openai.ChatMessagePartTypeText,
						Text: userText,
					},
					{
						Type: openai.ChatMessagePartTypeImageURL,
						ImageURL: &openai.ChatMessageImageURL{
							URL: imageURL,
						},
					},
				},
			},
		},
		MaxTokens: 900,
		User:      strings.TrimSpace(userID),
	}

	resp, err := client.CreateChatCompletion(context.Background(), req)
	if err != nil {
		log.Printf("[Photo] 视觉分析失败: %v", err)
		return "", false
	}
	if len(resp.Choices) == 0 {
		return "", false
	}
	reply := strings.TrimSpace(resp.Choices[0].Message.Content)
	if reply == "" {
		return "", false
	}
	return reply, true
}
