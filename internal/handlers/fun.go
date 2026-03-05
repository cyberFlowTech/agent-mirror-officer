package handlers

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
	"sync"
	"time"

	agentsdk "github.com/cyberFlowTech/zapry-agents-sdk-go"
)

var (
	playRandMu sync.Mutex
	playRand   = rand.New(rand.NewSource(time.Now().UnixNano()))
	playState  = newPlayPendingStore(10 * time.Minute)
)

var eventCards = []string{
	"窗口突开：外部机会只持续 90 天，必须在速度和完备度之间二选一。",
	"关键人波动：核心成员可能离开，当前方案对单点依赖过高。",
	"资源错配：预算没变，但用户需求方向已转向，继续旧路线会加速消耗。",
	"竞争升级：对手开始打价格战，你需要决定跟进、绕开还是差异化。",
	"舆情放大：一次小失误会被放大，必须先补安全边界再冲增长。",
}

var challengeCards = []string{
	"你要在 6 周内交付一个新能力，只能保留两项：速度、质量、范围。你舍弃哪一项？",
	"团队只有一次试错预算：你会先验证需求、技术可行性，还是商业模式？",
	"短期收入和长期护城河冲突时，你会怎么设置 30 天内的优先级？",
	"用户增长停滞，但系统稳定性也在下滑。你会先修稳定性还是先推增长活动？",
}

var historyEasterEggs = []string{
	"历史彩蛋：多数团队不是输在方向，而是输在“正确方向上的错误节奏”。",
	"历史彩蛋：组织在转型期最常见误判，是把局部效率当成整体战略胜利。",
	"历史彩蛋：窗口期策略里，先定义止损线的团队，长期存活率明显更高。",
	"历史彩蛋：看似激进的胜利，背后通常有一套极其保守的风险对冲。",
}

type playPendingState struct {
	Mode      string
	UpdatedAt time.Time
}

type playPendingStore struct {
	mu      sync.Mutex
	ttl     time.Duration
	pending map[string]playPendingState
}

func newPlayPendingStore(ttl time.Duration) *playPendingStore {
	return &playPendingStore{
		ttl:     ttl,
		pending: make(map[string]playPendingState),
	}
}

func (s *playPendingStore) set(chatID, userID, mode string) {
	key := playPendingKey(chatID, userID)
	if key == "" || strings.TrimSpace(mode) == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(time.Now())
	s.pending[key] = playPendingState{
		Mode:      strings.TrimSpace(mode),
		UpdatedAt: time.Now(),
	}
}

func (s *playPendingStore) pop(chatID, userID string) (playPendingState, bool) {
	key := playPendingKey(chatID, userID)
	if key == "" {
		return playPendingState{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(time.Now())
	state, ok := s.pending[key]
	if !ok {
		return playPendingState{}, false
	}
	delete(s.pending, key)
	return state, true
}

func (s *playPendingStore) get(chatID, userID string) (playPendingState, bool) {
	key := playPendingKey(chatID, userID)
	if key == "" {
		return playPendingState{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(time.Now())
	state, ok := s.pending[key]
	return state, ok
}

func (s *playPendingStore) clear(chatID, userID string) {
	key := playPendingKey(chatID, userID)
	if key == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.pending, key)
}

func (s *playPendingStore) pruneLocked(now time.Time) {
	for key, state := range s.pending {
		if now.Sub(state.UpdatedAt) > s.ttl {
			delete(s.pending, key)
		}
	}
}

func playPendingKey(chatID, userID string) string {
	chatID = strings.TrimSpace(chatID)
	userID = strings.TrimSpace(userID)
	if chatID == "" {
		return ""
	}
	if userID == "" {
		return chatID + ":*"
	}
	return chatID + ":" + userID
}

// PlayCommand 处理 /play 入口命令（展示菜单）。
func PlayCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:/play")
	safeSend(bot, u.Message.Chat.ID, buildPlayMenuText())
}

func SnapshotCommand(bot *agentsdk.AgentAPI, u agentsdk.Update)  { handlePlayModeCommand(bot, u, "/snapshot", "snapshot") }
func DevilCommand(bot *agentsdk.AgentAPI, u agentsdk.Update)     { handlePlayModeCommand(bot, u, "/devil", "devil") }
func CrossroadCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) { handlePlayModeCommand(bot, u, "/crossroad", "crossroad") }
func FailsafeCommand(bot *agentsdk.AgentAPI, u agentsdk.Update)  { handlePlayModeCommand(bot, u, "/failsafe", "failsafe") }
func RadarCommand(bot *agentsdk.AgentAPI, u agentsdk.Update)     { handlePlayModeCommand(bot, u, "/radar", "radar") }
func TempoCommand(bot *agentsdk.AgentAPI, u agentsdk.Update)     { handlePlayModeCommand(bot, u, "/tempo", "tempo") }
func WagerCommand(bot *agentsdk.AgentAPI, u agentsdk.Update)     { handlePlayModeCommand(bot, u, "/wager", "wager") }
func EasterCommand(bot *agentsdk.AgentAPI, u agentsdk.Update)    { handlePlayModeCommand(bot, u, "/easter", "easter") }
func EventCommand(bot *agentsdk.AgentAPI, u agentsdk.Update)     { handlePlayModeCommand(bot, u, "/event", "event") }
func ChallengeCommand(bot *agentsdk.AgentAPI, u agentsdk.Update) { handlePlayModeCommand(bot, u, "/challenge", "challenge") }
func DiceCommand(bot *agentsdk.AgentAPI, u agentsdk.Update)      { handlePlayModeCommand(bot, u, "/dice", "dice") }
func CoinCommand(bot *agentsdk.AgentAPI, u agentsdk.Update)      { handlePlayModeCommand(bot, u, "/coin", "coin") }

func handlePlayModeCommand(bot *agentsdk.AgentAPI, u agentsdk.Update, cmd, mode string) {
	if u.Message == nil || u.Message.Chat == nil {
		return
	}
	logClientRequest(u, "command:"+cmd)
	raw := strings.TrimSpace(u.Message.Text)
	payload := strings.TrimSpace(strings.TrimPrefix(raw, cmd))
	handlePlayMode(bot, u, mode, payload)
}

func buildPlayMenuText() string {
	return "趣味互动（不脱离决策）：\n" +
		"/snapshot 10 秒快照（结论+风险）\n" +
		"/devil    反方视角（专找盲点）\n" +
		"/crossroad A/B 路线代价对比\n" +
		"/failsafe 止损动作优先\n" +
		"/radar    决策盲点雷达\n" +
		"/tempo    决策节奏器（快/慢/停）\n" +
		"/wager    赔率声明（下注视角）\n" +
		"/easter   历史彩蛋一句话\n" +
		"/event    抽历史事件卡\n" +
		"/challenge 抽决策挑战题\n\n" +
		"轻娱乐：/dice 或 /coin"
}

func handlePlayMode(bot *agentsdk.AgentAPI, u agentsdk.Update, mode, payload string) {
	chatID := u.Message.Chat.ID

	switch mode {
	case "snapshot":
		safeSend(bot, chatID, "快照模式已开启。给我一句当前议题，我会回你：一句结论 + 一条最大风险。")
	case "devil":
		safeSend(bot, chatID, "挑战者模式已开启。把你的当前方案发我，我会从反方立场指出 2 个高概率盲点。")
	case "crossroad":
		safeSend(bot, chatID, "岔路口模式已开启。请给我 A/B 两条路线，我会按时间、资源、可逆性做对比。")
	case "failsafe":
		safeSend(bot, chatID, "止损模式已开启。描述你最担心的失败场景，我先给最小止损动作（24 小时内可执行）。")
	case "radar":
		playState.set(getChatID(u), getUserID(u), "radar")
		safeSend(bot, chatID, "盲点雷达已开启。请用一句话回复你的当前方案，我会给你 3 个最可能忽略的变量。")
	case "tempo":
		if strings.TrimSpace(payload) == "" {
			safeSend(bot, chatID, "决策节奏器：请发一句当前局势（例如“现金流只够3个月，竞争在加速”），我给你“该快/该慢/先停24h”的建议。")
		} else {
			safeSend(bot, chatID, buildTempoSuggestion(payload))
		}
	case "wager":
		if strings.TrimSpace(payload) == "" {
			safeSend(bot, chatID, "赔率声明模式：把你要下注的决策发我，我会给“胜率区间 + 最大回撤 + 最小试错注码”。")
		} else {
			safeSend(bot, chatID, buildWagerStatement(payload))
		}
	case "easter":
		safeSend(bot, chatID, pickOne(historyEasterEggs))
	case "event":
		card := pickOne(eventCards)
		safeSend(bot, chatID, "历史事件卡：\n"+card+"\n\n你可以回复“继续镜像”，我会基于这张卡给四段式建议。")
	case "challenge":
		card := pickOne(challengeCards)
		playState.set(getChatID(u), getUserID(u), "challenge")
		safeSend(bot, chatID, "决策挑战题：\n"+card+"\n\n回复你的答案，我会给你一版“镜像官点评 + 反直觉提醒”。")
	case "dice":
		n := playRandInt(6) + 1
		safeSend(bot, chatID, fmt.Sprintf("🎲 骰子结果：%d。\n建议：先把这轮决策的风险温度标成低/中/高，再决定推进节奏。", n))
	case "coin":
		if playRandInt(2) == 0 {
			safeSend(bot, chatID, "🪙 正面：先推进。先写下 3 条可验证假设，避免盲冲。")
		} else {
			safeSend(bot, chatID, "🪙 反面：先观测。先做一轮低成本验证，再决定是否加注。")
		}
	default:
		safeSend(bot, chatID, "没识别这个模式。可用：`/snapshot|/devil|/crossroad|/failsafe|/radar|/tempo|/wager|/easter|/event|/challenge|/dice|/coin`")
	}
}

// handleFunShortcut 支持非命令的趣味快捷触发。
func handleFunShortcut(bot *agentsdk.AgentAPI, u agentsdk.Update, input string) bool {
	if u.Message == nil || u.Message.Chat == nil {
		return false
	}
	if consumePlayPendingIfAny(bot, u, input) {
		return true
	}

	text := normalizePlayInput(input)
	switch text {
	case "来点好玩的", "玩点什么", "无聊", "小游戏", "来个小游戏":
		safeSend(bot, u.Message.Chat.ID, "给你三个“好玩但有用”的选项：\n1) /snapshot\n2) /devil\n3) /crossroad")
		return true
	case "抽张卡", "抽一张卡", "来张事件卡":
		safeSend(bot, u.Message.Chat.ID, "历史事件卡：\n"+pickOne(eventCards))
		return true
	case "镜官来个快照", "来个快照", "快照模式":
		safeSend(bot, u.Message.Chat.ID, "快照模式：把议题发来，我用一句结论 + 一条风险回复你。")
		return true
	case "盲点雷达", "雷达模式":
		playState.set(getChatID(u), getUserID(u), "radar")
		safeSend(bot, u.Message.Chat.ID, "盲点雷达：回一句你的方案，我会给 3 个高概率盲点。")
		return true
	case "节奏器", "决策节奏", "该快还是该慢":
		safeSend(bot, u.Message.Chat.ID, "决策节奏器：把当前局势发我，我给你“快/慢/停24h”建议。")
		return true
	case "赔率声明", "下注视角", "这题怎么下注":
		safeSend(bot, u.Message.Chat.ID, "赔率声明：发你的决策，我给胜率区间、最大回撤和试错注码。")
		return true
	case "历史彩蛋", "来个彩蛋":
		safeSend(bot, u.Message.Chat.ID, pickOne(historyEasterEggs))
		return true
	case "反方视角", "挑战者模式", "唱反调":
		safeSend(bot, u.Message.Chat.ID, "反方视角：把方案发来，我专门找最容易忽略的盲点。")
		return true
	case "ab对比", "a/b对比", "岔路口模式":
		safeSend(bot, u.Message.Chat.ID, "A/B 对比：给我两条路线，我按代价和可逆性给你拆开。")
		return true
	case "先说止损", "止损模式":
		safeSend(bot, u.Message.Chat.ID, "止损模式：告诉我最坏场景，我先给 24 小时止损动作。")
		return true
	default:
		return false
	}
}

func consumePlayPendingIfAny(bot *agentsdk.AgentAPI, u agentsdk.Update, input string) bool {
	chatID := getChatID(u)
	userID := getUserID(u)
	state, ok := playState.get(chatID, userID)
	if !ok {
		return false
	}

	answer := strings.TrimSpace(input)
	if answer == "" {
		return true
	}
	if isPlayCancelPhrase(answer) {
		playState.clear(chatID, userID)
		safeSend(bot, chatID, "好的，挑战题先暂停。你随时可以再发 /challenge。")
		return true
	}

	switch state.Mode {
	case "challenge":
		playState.clear(chatID, userID)
		safeSend(bot, chatID, buildChallengeReview(answer))
		return true
	case "radar":
		playState.clear(chatID, userID)
		safeSend(bot, chatID, buildBlindspotRadar(answer))
		return true
	default:
		return false
	}
}

func buildBlindspotRadar(answer string) string {
	text := strings.TrimSpace(answer)
	lower := strings.ToLower(text)

	blind1 := "时间窗口：你是否明确了“最晚决策点”和错过成本？"
	blind2 := "组织负载：关键执行人是否过载，是否存在单点依赖？"
	blind3 := "验证闭环：有没有 7 天内可证伪的指标与止损线？"

	if strings.Contains(lower, "增长") || strings.Contains(lower, "拉新") || strings.Contains(lower, "投放") {
		blind1 = "渠道质量：增长数字上去后，留存和付费是否同步？"
	}
	if strings.Contains(lower, "平台") || strings.Contains(lower, "重构") || strings.Contains(lower, "迁移") {
		blind2 = "迁移债务：过渡期的兼容成本和回滚路径是否清晰？"
	}
	if strings.Contains(lower, "现金流") || strings.Contains(lower, "预算") || strings.Contains(lower, "成本") {
		blind3 = "资金止损：现金流下降到什么阈值时必须切换策略？"
	}

	return "【决策盲点雷达】\n" +
		"- 盲点1：" + blind1 + "\n" +
		"- 盲点2：" + blind2 + "\n" +
		"- 盲点3：" + blind3 + "\n\n" +
		"建议：先选 1 个盲点，写成 7 天可验证假设，我再帮你做四段式镜像。"
}

func buildChallengeReview(answer string) string {
	text := strings.TrimSpace(answer)
	lower := strings.ToLower(text)

	strength := "你有明确取舍意识，没有把问题当成“全都要”。"
	if strings.Contains(lower, "验证") || strings.Contains(lower, "试错") || strings.Contains(lower, "实验") {
		strength = "你把“验证”放在前面，这能显著降低方向性失误。"
	} else if strings.Contains(lower, "现金流") || strings.Contains(lower, "成本") || strings.Contains(lower, "预算") {
		strength = "你优先考虑资源约束，说明决策有现实感，不是空中战略。"
	}

	blindspot := "可能忽略了时间窗口：正确方向如果节奏错误，也会输在执行时点。"
	if strings.Contains(lower, "快") || strings.Contains(lower, "先做") || strings.Contains(lower, "上线") {
		blindspot = "可能低估了质量债务：短期提速后，返工会吞掉后续窗口期。"
	} else if strings.Contains(lower, "稳") || strings.Contains(lower, "先修") || strings.Contains(lower, "保守") {
		blindspot = "可能低估了机会成本：过度求稳会让外部窗口被竞争对手先占。"
	}

	action := "24 小时内把当前方案写成 3 条可验证假设，并为每条定义“通过/失败”阈值。"
	anti := "反直觉提醒：真正的风险通常不是“选错”，而是“无法快速证伪错的那条路”。"

	return "【挑战题点评】\n" +
		"- 你的强点：" + strength + "\n" +
		"- 可能盲点：" + blindspot + "\n" +
		"- 修正动作：" + action + "\n" +
		"- 反直觉提醒：" + anti + "\n\n" +
		"如需，我可以继续把你的答案做成完整四段式镜像建议。"
}

func isPlayCancelPhrase(text string) bool {
	normalized := normalizePlayInput(text)
	switch normalized {
	case "取消", "算了", "先不玩了", "不用了", "不回答了", "cancel", "stop":
		return true
	default:
		return false
	}
}

func parsePlayMode(raw string) (string, string) {
	text := strings.TrimSpace(raw)
	if text == "" {
		return "", ""
	}

	fields := strings.Fields(text)
	if len(fields) < 2 {
		return "", ""
	}
	mode := strings.ToLower(strings.TrimSpace(fields[1]))
	mode = strings.TrimPrefix(mode, "@")
	payload := ""
	if len(fields) > 2 {
		payload = strings.TrimSpace(strings.Join(fields[2:], " "))
	}
	return mode, payload
}

func normalizePlayInput(s string) string {
	replacer := strings.NewReplacer("，", "", ",", "", "。", "", "！", "", "!", "", "？", "", "?", "", " ", "", "\n", "")
	return strings.ToLower(strings.TrimSpace(replacer.Replace(s)))
}

func pickOne(items []string) string {
	if len(items) == 0 {
		return ""
	}
	return items[playRandInt(len(items))]
}

func buildTempoSuggestion(input string) string {
	text := strings.TrimSpace(input)
	lower := strings.ToLower(text)

	tempo := "先慢后快"
	why := "信息还不够对称，先做一次小范围验证，再决定是否加速。"
	action := "24 小时内定义一个可量化验证指标，并设置止损线。"

	if strings.Contains(lower, "现金流") || strings.Contains(lower, "只够") || strings.Contains(lower, "窗口期") {
		tempo = "该快"
		why = "你面临明显时间/资金窗口约束，拖延的机会成本更高。"
		action = "先推进最小可行动作（MVA），把验证周期压到 7 天内。"
	} else if strings.Contains(lower, "故障") || strings.Contains(lower, "崩") || strings.Contains(lower, "稳定性") || strings.Contains(lower, "事故") {
		tempo = "先停24h"
		why = "当前风险偏不可逆，继续推进可能放大损失。"
		action = "先把高风险点封顶，再恢复推进节奏。"
	}

	return "【决策节奏器】\n" +
		"- 节奏建议：" + tempo + "\n" +
		"- 判断依据：" + why + "\n" +
		"- 下一步：" + action
}

func buildWagerStatement(input string) string {
	text := strings.TrimSpace(input)
	lower := strings.ToLower(text)

	winRange := "45%-60%"
	maxDrawdown := "最大回撤：中（资源消耗约 1 个冲刺周期）"
	betSize := "试错注码：总资源的 10%-20%，先小注验证。"

	if strings.Contains(lower, "全量") || strings.Contains(lower, "重构") || strings.Contains(lower, "平台") {
		winRange = "35%-50%"
		maxDrawdown = "最大回撤：高（可能出现连续返工与节奏失控）"
		betSize = "试错注码：先做 5%-10% 范围灰度，不建议一次性重注。"
	} else if strings.Contains(lower, "优化") || strings.Contains(lower, "局部") || strings.Contains(lower, "迭代") {
		winRange = "55%-70%"
		maxDrawdown = "最大回撤：低到中（可回滚）"
		betSize = "试错注码：15%-25%，以可回滚为前提。"
	}

	return "【赔率声明】\n" +
		"- 议题：" + text + "\n" +
		"- 胜率区间：" + winRange + "\n" +
		"- " + maxDrawdown + "\n" +
		"- " + betSize + "\n" +
		"- 提醒：这不是判断题，是赔率题；先算输得起的代价。"
}

func playRandInt(max int) int {
	if max <= 0 {
		return 0
	}
	playRandMu.Lock()
	defer playRandMu.Unlock()
	v := playRand.Intn(max)
	log.Printf("[Play] rand=%d max=%d", v, max)
	return v
}
