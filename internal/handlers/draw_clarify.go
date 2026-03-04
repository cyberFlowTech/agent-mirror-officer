package handlers

import (
	"log"
	"regexp"
	"strings"
	"sync"
	"time"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

const drawClarifyTTL = 3 * time.Minute

var (
	genericDrawPromptPattern = regexp.MustCompile(`(?i)^(分析|历史镜像|镜像分析|给建议|帮我分析|帮我判断|来个建议|mirror)$`)
	drawPromptNoisePattern   = regexp.MustCompile(`[，,。.!！?？~、\s]+`)
	drawClarifyStateStore    = newDrawClarifyStore(drawClarifyTTL)
)

type drawClarifyState struct {
	UpdatedAt time.Time
}

type drawClarifyStore struct {
	mu      sync.Mutex
	ttl     time.Duration
	pending map[string]drawClarifyState
}

func newDrawClarifyStore(ttl time.Duration) *drawClarifyStore {
	return &drawClarifyStore{
		ttl:     ttl,
		pending: make(map[string]drawClarifyState),
	}
}

func (s *drawClarifyStore) set(chatID, userID string) {
	key := drawClarifyKey(chatID, userID)
	if key == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(time.Now())
	s.pending[key] = drawClarifyState{UpdatedAt: time.Now()}
}

func (s *drawClarifyStore) clear(chatID, userID string) {
	key := drawClarifyKey(chatID, userID)
	if key == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.pending, key)
}

func (s *drawClarifyStore) has(chatID, userID string) bool {
	key := drawClarifyKey(chatID, userID)
	if key == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(time.Now())
	_, ok := s.pending[key]
	return ok
}

func (s *drawClarifyStore) pruneLocked(now time.Time) {
	for key, state := range s.pending {
		if now.Sub(state.UpdatedAt) > s.ttl {
			delete(s.pending, key)
		}
	}
}

func drawClarifyKey(chatID, userID string) string {
	chatID = strings.TrimSpace(chatID)
	userID = strings.TrimSpace(userID)
	if chatID == "" || userID == "" {
		return ""
	}
	return chatID + ":" + userID
}

// consumeClarifyPromptIfPending returns:
// - prompt: clarified prompt when ready for analysis
// - handled: whether the current message has been fully handled
func consumeClarifyPromptIfPending(bot *agentsdk.AgentAPI, u agentsdk.Update, input string) (string, bool) {
	chatID := getChatID(u)
	userID := getUserID(u)
	if !drawClarifyStateStore.has(chatID, userID) {
		return "", false
	}

	message := strings.TrimSpace(input)
	if isDrawCancelPhrase(message) {
		drawClarifyStateStore.clear(chatID, userID)
		safeSend(bot, chatID, "好的，那我先不分析啦。你随时告诉我想讨论的决策议题。")
		log.Printf("[DrawFlow] event=clarify_cancelled chat=%s user=%s", chatID, userID)
		return "", true
	}

	if needsDrawClarification(message) {
		safeSend(bot, chatID, buildDrawClarifyQuestion(message))
		log.Printf("[DrawFlow] event=clarify_asked chat=%s user=%s reason=still_vague", chatID, userID)
		return "", true
	}

	drawClarifyStateStore.clear(chatID, userID)
	log.Printf("[DrawFlow] event=clarify_consumed chat=%s user=%s prompt=%s", chatID, userID, truncateText(message, 60))
	return message, false
}

func ensureDrawPromptReady(bot *agentsdk.AgentAPI, u agentsdk.Update, prompt string) (string, bool) {
	prompt = strings.TrimSpace(prompt)
	if !needsDrawClarification(prompt) {
		return prompt, true
	}

	chatID := getChatID(u)
	userID := getUserID(u)
	drawClarifyStateStore.set(chatID, userID)
	safeSend(bot, chatID, buildDrawClarifyQuestion(prompt))
	log.Printf("[DrawFlow] event=clarify_asked chat=%s user=%s reason=vague_prompt", chatID, userID)
	return "", false
}

func buildDrawClarifyQuestion(prompt string) string {
	if strings.TrimSpace(prompt) == "" {
		return "想帮你判断得更准一点，告诉我这三点中的 1~2 个就行：决策对象、当前阶段、关键约束。"
	}
	return "我可以马上给你历史镜像建议。为了更贴近你的议题，再补充 1~2 个细节吧：决策对象、阶段、关键约束。"
}

func needsDrawClarification(prompt string) bool {
	normalized := normalizeDrawPromptForDecision(prompt)
	if normalized == "" {
		return true
	}
	if genericDrawPromptPattern.MatchString(normalized) {
		return true
	}
	if strings.Contains(normalized, "分析一下") || strings.Contains(normalized, "给点建议") ||
		strings.Contains(normalized, "帮我判断") || strings.Contains(normalized, "历史镜像") {
		return true
	}
	if strings.Contains(normalized, "随便") || strings.Contains(normalized, "都行") ||
		strings.Contains(normalized, "你看着办") || strings.Contains(normalized, "都可以") {
		return true
	}
	return len([]rune(normalized)) <= 3
}

func normalizeDrawPromptForDecision(prompt string) string {
	normalized := strings.ToLower(strings.TrimSpace(prompt))
	normalized = drawPromptNoisePattern.ReplaceAllString(normalized, "")
	return normalized
}

func isDrawCancelPhrase(text string) bool {
	normalized := normalizeDrawPromptForDecision(text)
	switch normalized {
	case "取消", "算了", "先不分析", "不用了", "不看了", "cancel", "stop":
		return true
	default:
		return false
	}
}
