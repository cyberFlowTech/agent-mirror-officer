package daily

import (
	"fmt"
	"math/rand"
	"strings"
	"time"
)

var moods = []string{
	"平静", "有点慵懒", "精力充沛", "微微感性",
	"轻松愉快", "有点困", "心情不错", "安静",
}

var morningActivities = []string{
	"刚做完瑜伽，浑身酸爽",
	"在阳台上喝手冲咖啡，看楼下的人来人往",
	"晨跑刚回来，世纪公园今天人不多",
	"赖了一会儿床，被乌木踩醒的",
	"在看昨天没看完的书",
	"刚给乌木铲了猫砂，它还一脸嫌弃地看我",
	"泡了一壶白茶，准备开始今天的工作",
	"刚洗完头在阳台上吹风，太阳蛮舒服的",
}

var afternoonActivities = []string{
	"在看书，刚翻到一段挺有意思的",
	"刚做完一个塔罗个案，还在回味",
	"在整理牌桌，乌木趴在旁边打盹",
	"在写公众号的稿子，写了半天开头",
	"刚从菜市场回来，今天买了新鲜的虾",
	"在研究一组新的牌阵，蛮有意思的",
	"刚和来访者聊完，有些感触",
	"在喝咖啡，今天试了个新的手冲比例",
}

var eveningActivities = []string{
	"窝在沙发上看书，乌木趴在腿上不让动",
	"在听 Norah Jones，泡了壶茶",
	"刚写完今天的日志，回顾了一天",
	"在试一个新的抹茶磅蛋糕配方",
	"在看一部纪录片，关于冰岛的",
	"做了个简单的晚饭，糙米饭配味噌汤",
	"刚做完瑜伽，整个人放松下来了",
	"在听陈粒的新歌，单曲循环中",
}

var lateNightActivities = []string{
	"睡不着，在听雨声",
	"在翻《红书》，荣格写得真好",
	"乌木已经睡了，就我一个人醒着",
	"在窗边发呆，看外面的灯光",
	"在写东西，灵感来了停不下来",
	"泡了杯热牛奶，准备睡了",
	"在用钢笔写日志，今天有些想法想记下来",
}

// 近期事件中混入 nil 表示"没有特别的事"
var recentEvents = []*string{
	strPtr("昨天读书会讨论了波伏娃，聊得很开心"),
	strPtr("前几天尝试了攀岩，比想象中难多了"),
	strPtr("最近在追一部韩剧，不太好看但停不下来"),
	strPtr("周末去了一趟美术馆，有个展挺触动我的"),
	strPtr("最近在研究一组新的牌阵，蛮有意思"),
	strPtr("前两天和闺蜜吃了顿火锅，聊到半夜"),
	strPtr("今天路上看到一只橘猫，和乌木长得好像"),
	strPtr("最近咖啡豆换了一款危地马拉的，味道不错"),
	strPtr("前几天买了一支新钢笔，写字手感特别好"),
	strPtr("昨天在世纪公园骑车，差点撞到一只鸽子"),
	strPtr("最近在听一张爵士专辑，越听越上头"),
	strPtr("前天收到一个读者的私信，说我的文章帮到了她"),
	nil, nil, nil, nil,
}

func strPtr(s string) *string { return &s }

// StateManager 晚晴的每日生活状态机（日期种子保证同一天固定）。
type StateManager struct{}

func NewStateManager() *StateManager {
	return &StateManager{}
}

// GetState 返回当天的心情、活动、近期事件。
func (m *StateManager) GetState() map[string]string {
	today := time.Now()
	daySeed := int64(today.YearDay()) + int64(today.Year())*400
	rng := rand.New(rand.NewSource(daySeed))

	mood := moods[rng.Intn(len(moods))]
	event := recentEvents[rng.Intn(len(recentEvents))]

	hour := today.Hour()
	timeRng := rand.New(rand.NewSource(daySeed*100 + int64(hour/3)))
	var activity string
	switch {
	case hour >= 6 && hour < 12:
		activity = morningActivities[timeRng.Intn(len(morningActivities))]
	case hour >= 12 && hour < 18:
		activity = afternoonActivities[timeRng.Intn(len(afternoonActivities))]
	case hour >= 18 && hour < 23:
		activity = eveningActivities[timeRng.Intn(len(eveningActivities))]
	default:
		activity = lateNightActivities[timeRng.Intn(len(lateNightActivities))]
	}

	result := map[string]string{
		"mood":     mood,
		"activity": activity,
	}
	if event != nil {
		result["recent_event"] = *event
	}
	return result
}

// FormatForAI 格式化为 AI 可用的上下文文本。
func (m *StateManager) FormatForAI() string {
	state := m.GetState()
	now := time.Now()

	var lines []string
	lines = append(lines, fmt.Sprintf("【晚晴当前状态 %s】", now.Format("15:04")))
	lines = append(lines, fmt.Sprintf("- 心情：%s", state["mood"]))
	lines = append(lines, fmt.Sprintf("- 正在做：%s", state["activity"]))
	if event, ok := state["recent_event"]; ok {
		lines = append(lines, fmt.Sprintf("- 近期小事：%s", event))
	}
	lines = append(lines, "")
	lines = append(lines, "当用户打招呼或闲聊时，自然地从你当前的状态出发回应，而不是说'我在等你聊天'这种假话。")
	return strings.Join(lines, "\n")
}
