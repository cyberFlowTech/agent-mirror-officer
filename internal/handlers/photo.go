package handlers

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
	openai "github.com/sashabaranov/go-openai"

	"history-mirror-officer-go/internal/services/chat"
)

var (
	photoSkillPromptOnce sync.Once
	photoSkillPrompt     string
	loadPhotoSkillFn     = loadPhotoSkillMarkdown
	photoPendingState    = newPhotoPendingStore(10 * time.Minute)
)

type photoPendingStore struct {
	mu      sync.Mutex
	ttl     time.Duration
	pending map[string]time.Time
}

func newPhotoPendingStore(ttl time.Duration) *photoPendingStore {
	return &photoPendingStore{
		ttl:     ttl,
		pending: make(map[string]time.Time),
	}
}

func (s *photoPendingStore) set(chatID, userID string, allowAnyUser bool) {
	key := photoPendingKey(chatID, userID)
	if key == "" && !allowAnyUser {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(time.Now())
	if key != "" {
		s.pending[key] = time.Now()
	}
	if allowAnyUser {
		s.pending[photoPendingAnyUserKey(chatID)] = time.Now()
	}
}

func (s *photoPendingStore) pop(chatID, userID string) bool {
	key := photoPendingKey(chatID, userID)
	anyKey := photoPendingAnyUserKey(chatID)
	if key == "" && anyKey == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(time.Now())
	if key != "" {
		if _, ok := s.pending[key]; ok {
			delete(s.pending, key)
			// 单用户命中后，同步清理群级兜底，避免被重复消费。
			delete(s.pending, anyKey)
			return true
		}
	}
	if anyKey != "" {
		if _, ok := s.pending[anyKey]; ok {
			delete(s.pending, anyKey)
			return true
		}
	}
	return false
}

func (s *photoPendingStore) pruneLocked(now time.Time) {
	for key, ts := range s.pending {
		if now.Sub(ts) > s.ttl {
			delete(s.pending, key)
		}
	}
}

func photoPendingKey(chatID, userID string) string {
	chatID = strings.TrimSpace(chatID)
	userID = strings.TrimSpace(userID)
	if chatID == "" || userID == "" {
		return ""
	}
	return chatID + ":" + userID
}

func photoPendingAnyUserKey(chatID string) string {
	chatID = strings.TrimSpace(chatID)
	if chatID == "" {
		return ""
	}
	return chatID + ":*"
}

// PhotoCommand 处理 /photo [场景说明] 命令。
func PhotoCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/photo")
	raw := strings.TrimSpace(photoCommandText(u.Message))
	prompt := extractCommandPayload(raw, "photo")

	if prompt == "" {
		allowAnyUser := u.Message.Chat.Type == "group" || u.Message.Chat.Type == "supergroup"
		photoPendingState.set(getChatID(u), getUserID(u), allowAnyUser)
		text := "已进入照片分析等待模式，请在 10 分钟内发一张图片（可附一句说明）。\n例如：夜景人像，人物偏暗。"
		if allowAnyUser {
			text = "已进入照片分析等待模式（10 分钟）。\n请直接“回复我这条消息”再发送图片（可附一句说明），无需 @。"
			safeSend(bot, u.Message.Chat.ID, text, map[string]interface{}{
				"force_reply": true,
				"selective":   true,
			})
			return
		}
		safeSend(bot, u.Message.Chat.ID, text)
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
	raw := strings.TrimSpace(photoCommandText(u.Message))
	prompt := extractCommandPayload(raw, "photoplan")
	if prompt == "" {
		safeSend(bot, u.Message.Chat.ID, "把目标和场景给我，我给你一版可执行拍摄计划。\n例如：/photoplan 咖啡店人像，风格干净，30分钟内出片。")
		return
	}
	handlePhotoPlan(bot, u, prompt)
}

// PhotoURLCommand 处理 /photo_url <图片链接> [说明]。
// 完全绕开群聊媒体投递限制，直接通过 URL 分析图片。
func PhotoURLCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/photo_url")
	raw := strings.TrimSpace(photoCommandText(u.Message))
	payload := extractCommandPayload(raw, "photo_url")
	if payload == "" {
		safeSend(bot, u.Message.Chat.ID,
			"用法：/photo_url <图片链接> [场景说明]\n"+
				"例如：/photo_url https://example.com/photo.jpg 夜景人像，人物偏暗")
		return
	}

	imageURL, scene := splitFirstToken(payload)
	if !strings.HasPrefix(imageURL, "http://") && !strings.HasPrefix(imageURL, "https://") {
		safeSend(bot, u.Message.Chat.ID, "第一个参数需要是 http/https 开头的图片链接。")
		return
	}
	if scene == "" {
		scene = "用户未提供额外场景说明，请先基于图像本身给判断，再给需要补充的信息。"
	}

	chatID := u.Message.Chat.ID
	userID := getUserID(u)
	safeSend(bot, chatID, "收到图片链接，正在分析中，请稍等几秒。")

	if reply, ok := runPhotoVisionAnalysisByURL(imageURL, scene, userID); ok {
		safeSend(bot, chatID, reply)
		return
	}
	safeSend(bot, chatID, "图片分析失败，请检查链接是否可访问，或稍后再试。")
}

func splitFirstToken(s string) (string, string) {
	s = strings.TrimSpace(s)
	idx := strings.IndexAny(s, " \t\n")
	if idx < 0 {
		return s, ""
	}
	return s[:idx], strings.TrimSpace(s[idx+1:])
}

func runPhotoVisionAnalysisByURL(imageURL, scene, userID string) (string, bool) {
	if Cfg == nil || strings.TrimSpace(Cfg.OpenAIAPIKey) == "" {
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

	systemPrompt := buildPhotoVisionSystemPrompt()
	userText := "用户补充信息：" + scene

	req := openai.ChatCompletionRequest{
		Model: model,
		Messages: []openai.ChatCompletionMessage{
			{Role: openai.ChatMessageRoleSystem, Content: systemPrompt},
			{
				Role: openai.ChatMessageRoleUser,
				MultiContent: []openai.ChatMessagePart{
					{Type: openai.ChatMessagePartTypeText, Text: userText},
					{Type: openai.ChatMessagePartTypeImageURL, ImageURL: &openai.ChatMessageImageURL{URL: imageURL}},
				},
			},
		},
		MaxTokens: 900,
		User:      strings.TrimSpace(userID),
	}

	resp, err := client.CreateChatCompletion(context.Background(), req)
	if err != nil {
		log.Printf("[Photo] URL 视觉分析失败: %v", err)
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

// PhotoParamsCommand 处理 /photoparams [场景说明] 命令。
func PhotoParamsCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/photoparams")
	raw := strings.TrimSpace(photoCommandText(u.Message))
	prompt := extractCommandPayload(raw, "photoparams")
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
	if hasPhoto {
		safeSend(bot, chatID, "收到图片，正在分析中，请稍等几秒。")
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

	instruction := buildPhotoAnalysisInstruction(scene, hasPhoto)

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
	instruction := buildPhotoPlanInstruction(topic)
	runPhotoTextTask(bot, u, instruction)
}

func handlePhotoParams(bot *agentsdk.AgentAPI, u agentsdk.Update, topic string) {
	instruction := buildPhotoParamsInstruction(topic)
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
	if bot == nil || u.Message == nil || Cfg == nil {
		return "", false
	}
	if strings.TrimSpace(Cfg.OpenAIAPIKey) == "" {
		return "", false
	}

	fileID := extractImageFileID(u.Message)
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

	systemPrompt := buildPhotoVisionSystemPrompt()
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

func buildPhotoAnalysisInstruction(scene string, hasPhoto bool) string {
	instruction := photoSkillPromptText() + "\n\n任务：请根据用户提供的拍摄信息输出摄影分析建议。\n" +
		"输出结构：\n1) 一句话总评\n2) 关键问题（2-3条）\n3) 改进建议（3-5条）\n4) 下次拍摄参数建议\n" +
		"最后补充：建议下一步（MVA）与预期提升。\n" +
		"语气要求：克制、结构化、可执行。"
	if hasPhoto {
		instruction += "\n用户本次有上传照片；若缺少 EXIF，请结合画面与场景给建议，并说明参数置信度。"
	}
	return instruction + "\n\n场景信息：" + strings.TrimSpace(scene)
}

func buildPhotoPlanInstruction(topic string) string {
	return photoSkillPromptText() + "\n\n任务：你是摄影执行教练。根据用户目标输出 30-60 分钟可执行拍摄计划。\n" +
		"输出结构：\n1) 拍摄目标拆解（主体、氛围、交付）\n2) 机位与构图清单（3-5条）\n3) 现场流程（开拍前5分钟/拍摄中/收尾）\n4) 失败预案（光线、抖动、主体不配合）\n5) 最小可行成果（MVA，必须当天可完成）\n" +
		"语气要求：克制，直接可执行。\n\n用户目标：" + strings.TrimSpace(topic)
}

func buildPhotoParamsInstruction(topic string) string {
	return photoSkillPromptText() + "\n\n任务：你是摄影参数顾问。根据场景给出可直接起拍的参数建议。\n" +
		"输出结构：\n1) 推荐参数（快门/光圈/ISO/焦段或等效焦距）\n2) 为什么这样设（不超过3条）\n3) 三档备选（保守/标准/激进）\n4) 常见翻车点与补救动作\n5) 一句执行口令（现场可复述）\n" +
		"如果用户是手机拍摄，也要给手机可执行版本。\n\n场景：" + strings.TrimSpace(topic)
}

func buildPhotoVisionSystemPrompt() string {
	return photoSkillPromptText() + "\n\n任务：先看图，再结合用户补充信息输出摄影分析建议。\n" +
		"输出结构：\n1) 一句话总评\n2) 关键问题（2-3条）\n3) 改进建议（3-5条）\n4) 下次拍摄参数建议\n" +
		"最后补充：建议下一步（MVA）与预期提升。\n" +
		"语气要求：克制、结构化、可执行。"
}

func photoSkillPromptText() string {
	photoSkillPromptOnce.Do(func() {
		photoSkillPrompt = "你是摄影分析教练。必须遵循 photo-analysis skill 规范。"
		if content, err := loadPhotoSkillFn(); err == nil && strings.TrimSpace(content) != "" {
			photoSkillPrompt += "\n\n以下是 photo-analysis skill 原文，请严格按其约束执行：\n" + content
			return
		}
		photoSkillPrompt += "\n若 skill 文件不可用，至少保证输出包含：总评、关键问题、改进建议、参数建议、MVA、预期提升。"
	})
	return photoSkillPrompt
}

func loadPhotoSkillMarkdown() (string, error) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		return "", os.ErrNotExist
	}
	projectRoot := filepath.Join(filepath.Dir(thisFile), "..", "..")
	skillPath := filepath.Join(projectRoot, "skills", "photo-analysis", "SKILL.md")
	raw, err := os.ReadFile(skillPath)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

func consumePhotoPendingIfAny(bot *agentsdk.AgentAPI, u agentsdk.Update) bool {
	if u.Message == nil || !isImageMessage(u.Message) {
		return false
	}
	chatID := getChatID(u)
	userID := getUserID(u)
	if !photoPendingState.pop(chatID, userID) {
		return false
	}
	caption := parsePhotoSceneFromCaption(u.Message.Caption)
	handlePhotoAnalysis(bot, u, caption, true)
	return true
}

func parsePhotoSceneFromCaption(caption string) string {
	text := strings.TrimSpace(caption)
	if payload := extractCommandPayload(text, "photo"); payload != text {
		text = payload
	}
	return strings.TrimSpace(text)
}

func isImageMessage(msg *agentsdk.Message) bool {
	if msg == nil {
		return false
	}
	if len(msg.Photo) > 0 {
		return true
	}
	if msg.Document != nil {
		mime := strings.ToLower(strings.TrimSpace(msg.Document.MimeType))
		if strings.HasPrefix(mime, "image/") {
			return true
		}
	}
	return false
}

func extractImageFileID(msg *agentsdk.Message) string {
	if msg == nil {
		return ""
	}
	if len(msg.Photo) > 0 {
		return strings.TrimSpace(msg.Photo[len(msg.Photo)-1].FileID)
	}
	if msg.Document != nil {
		mime := strings.ToLower(strings.TrimSpace(msg.Document.MimeType))
		if strings.HasPrefix(mime, "image/") {
			return strings.TrimSpace(msg.Document.FileID)
		}
	}
	return ""
}

func photoCommandText(msg *agentsdk.Message) string {
	if msg == nil {
		return ""
	}
	if strings.TrimSpace(msg.Text) != "" {
		return msg.Text
	}
	return strings.TrimSpace(msg.Caption)
}

func extractCommandPayload(raw, command string) string {
	text := strings.TrimSpace(raw)
	if text == "" {
		return ""
	}
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return ""
	}
	first := strings.TrimSpace(fields[0])
	if !strings.HasPrefix(first, "/") {
		return text
	}
	cmd := strings.TrimPrefix(first, "/")
	parts := strings.SplitN(cmd, "@", 2)
	if strings.ToLower(strings.TrimSpace(parts[0])) != strings.ToLower(strings.TrimSpace(command)) {
		return text
	}
	if len(fields) == 1 {
		return ""
	}
	return strings.TrimSpace(strings.Join(fields[1:], " "))
}
