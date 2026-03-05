package memory

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"history-mirror-officer-go/internal/repository/sqlite"
)

const defaultPersonaMBTI = "INTJ"

// UserMemoryManager 管理用户长期记忆档案，带内存缓存（TTL=5min）。
type UserMemoryManager struct {
	cache    map[string]*cachedMemory
	cacheMu  sync.RWMutex
	cacheTTL time.Duration
}

type cachedMemory struct {
	data    map[string]interface{}
	expires time.Time
}

func NewUserMemoryManager() *UserMemoryManager {
	return &UserMemoryManager{
		cache:    make(map[string]*cachedMemory),
		cacheTTL: 5 * time.Minute,
	}
}

func (m *UserMemoryManager) GetUserMemory(userID string) (map[string]interface{}, error) {
	if cached := m.getFromCache(userID); cached != nil {
		return cached, nil
	}

	memory, err := m.loadFromDB(userID)
	if err != nil {
		return nil, err
	}
	m.setCache(userID, memory)
	return memory, nil
}

func (m *UserMemoryManager) SaveUserMemory(userID string, memory map[string]interface{}) error {
	if memory == nil {
		memory = createEmptyMemory(userID)
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	memory["last_updated"] = now

	raw, err := json.Marshal(memory)
	if err != nil {
		return fmt.Errorf("序列化记忆数据失败: %w", err)
	}

	userName := mapStr(memory, "user_name")
	if userName == "" {
		userName = "朋友"
	}
	convCount := mapInt(memory, "conversation_count")

	_, err = sqlite.GetDB().Exec(
		`INSERT INTO user_memories (user_id, user_name, memory_data, conversation_count, updated_at)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(user_id) DO UPDATE SET
		   user_name = excluded.user_name,
		   memory_data = excluded.memory_data,
		   conversation_count = excluded.conversation_count,
		   updated_at = excluded.updated_at`,
		userID, userName, string(raw), convCount, now,
	)
	if err != nil {
		log.Printf("❌ 保存档案失败 | 用户: %s | %v", userID, err)
		return err
	}

	m.setCache(userID, memory)
	log.Printf("💾 保存档案成功 | 用户: %s", userID)
	return nil
}

func (m *UserMemoryManager) UpdateUserMemory(userID string, updates map[string]interface{}) error {
	memory, err := m.GetUserMemory(userID)
	if err != nil {
		return err
	}
	deepMerge(memory, updates)
	memory["conversation_count"] = mapInt(memory, "conversation_count") + 1
	return m.SaveUserMemory(userID, memory)
}

func (m *UserMemoryManager) DeleteUserMemory(userID string) error {
	_, err := sqlite.GetDB().Exec("DELETE FROM user_memories WHERE user_id = ?", userID)
	if err != nil {
		log.Printf("❌ 删除档案失败 | 用户: %s | %v", userID, err)
		return err
	}
	m.invalidateCache(userID)
	log.Printf("🗑️ 删除档案成功 | 用户: %s", userID)
	return nil
}

// SetMBTI 设置用户 MBTI（写入 personality.mbti）。
func (m *UserMemoryManager) SetMBTI(userID, mbti string) error {
	mbti = strings.ToUpper(strings.TrimSpace(mbti))
	if mbti == "" {
		return fmt.Errorf("empty mbti")
	}
	mem, err := m.GetUserMemory(userID)
	if err != nil {
		return err
	}
	personality := mapMap(mem, "personality")
	if personality == nil {
		personality = map[string]interface{}{}
		mem["personality"] = personality
	}
	personality["mbti"] = mbti
	return m.SaveUserMemory(userID, mem)
}

// GetMBTI 读取用户 MBTI。
func (m *UserMemoryManager) GetMBTI(userID string) (string, error) {
	mem, err := m.GetUserMemory(userID)
	if err != nil {
		return "", err
	}
	return m.MBTIFromMemory(mem), nil
}

// MBTIFromMemory 从记忆对象提取 MBTI。
func (m *UserMemoryManager) MBTIFromMemory(mem map[string]interface{}) string {
	personality := mapMap(mem, "personality")
	mbti := strings.ToUpper(strings.TrimSpace(mapStr(personality, "mbti")))
	return mbti
}

// MBTIStyleHint 返回 MBTI 对应的话术风格提示词。
func MBTIStyleHint(mbti string) string {
	switch strings.ToUpper(strings.TrimSpace(mbti)) {
	case "INTJ", "INTP", "ENTJ", "ENTP":
		return "用户偏理性结构化。回复时先结论再逻辑，减少情绪化措辞，多给框架与取舍。"
	case "INFJ", "INFP", "ENFJ", "ENFP":
		return "用户偏价值驱动与共情沟通。回复时先认可动机，再给建议，语气温和但不空泛。"
	case "ISTJ", "ISFJ", "ESTJ", "ESFJ":
		return "用户偏务实执行。回复时强调步骤、边界和可落地动作，避免抽象空谈。"
	case "ISTP", "ISFP", "ESTP", "ESFP":
		return "用户偏体验与行动导向。回复时保持简洁直接，给可立即尝试的动作与反馈点。"
	default:
		return ""
	}
}

// DefaultPersonaMBTI 返回全局固定人格 MBTI。
func DefaultPersonaMBTI() string {
	return defaultPersonaMBTI
}

// FormatMemoryForAI 将用户档案格式化为 AI 可读文本（含时间感知）。
func (m *UserMemoryManager) FormatMemoryForAI(memory map[string]interface{}) string {
	if memory == nil || mapInt(memory, "conversation_count") == 0 {
		return ""
	}

	var parts []string

	userName := mapStr(memory, "user_name")
	if userName != "" && userName != "朋友" {
		parts = append(parts, fmt.Sprintf("- 用户的名字/昵称：%s", userName))
	}

	// 基本信息
	basic := mapMap(memory, "basic_info")
	var basicItems []string
	nickname := mapStr(basic, "nickname")
	if nickname != "" && nickname != userName {
		basicItems = append(basicItems, fmt.Sprintf("- 用户的昵称：%s", nickname))
	}
	for _, kv := range []struct{ key, label string }{
		{"age", "年龄"}, {"gender", "性别"}, {"location", "位置"},
		{"occupation", "职业"}, {"school", "学校"}, {"major", "专业"},
	} {
		val := mapStr(basic, kv.key)
		if val != "" {
			suffix := ""
			if kv.key == "age" {
				suffix = "岁"
			}
			basicItems = append(basicItems, fmt.Sprintf("- 用户的%s：%s%s", kv.label, val, suffix))
		}
	}
	if len(basicItems) > 0 {
		parts = append(parts, "用户基本信息：")
		parts = append(parts, basicItems...)
		parts = append(parts, "")
	}

	// 性格
	personality := mapMap(memory, "personality")
	traits := mapStrSlice(personality, "traits")
	if len(traits) > 0 {
		parts = append(parts, fmt.Sprintf("性格特点: %s", strings.Join(traits, ", ")))
	}
	values := mapStrSlice(personality, "values")
	if len(values) > 0 {
		parts = append(parts, fmt.Sprintf("价值观: %s", strings.Join(values, ", ")))
	}
	if len(traits) > 0 || len(values) > 0 {
		parts = append(parts, "")
	}
	if mbti := strings.ToUpper(strings.TrimSpace(mapStr(personality, "mbti"))); mbti != "" {
		parts = append(parts, fmt.Sprintf("MBTI: %s", mbti))
		parts = append(parts, "")
	}

	// 生活背景
	life := mapMap(memory, "life_context")
	hasLife := false
	rels := mapMap(life, "relationships")
	for _, kv := range []struct{ key, label string }{
		{"romantic", "感情"}, {"family", "家庭"}, {"friends", "朋友"},
	} {
		val := mapStr(rels, kv.key)
		if val != "" {
			if !hasLife {
				parts = append(parts, "生活背景:")
				hasLife = true
			}
			parts = append(parts, fmt.Sprintf("  %s: %s", kv.label, val))
		}
	}
	concerns := mapStrSlice(life, "concerns")
	if len(concerns) > 0 {
		if !hasLife {
			parts = append(parts, "生活背景:")
			hasLife = true
		}
		if len(concerns) > 3 {
			concerns = concerns[:3]
		}
		parts = append(parts, fmt.Sprintf("  当前困扰: %s", strings.Join(concerns, ", ")))
	}
	goals := mapStrSlice(life, "goals")
	if len(goals) > 0 {
		if len(goals) > 3 {
			goals = goals[:3]
		}
		parts = append(parts, fmt.Sprintf("  目标: %s", strings.Join(goals, ", ")))
	}
	events := mapStrSlice(life, "recent_events")
	if len(events) > 0 {
		parts = append(parts, fmt.Sprintf("  近期事件: %s", events[0]))
	}
	experiences := mapStrSlice(life, "experiences")
	if len(experiences) > 0 {
		if !hasLife {
			parts = append(parts, "生活背景:")
			hasLife = true
		}
		if len(experiences) > 5 {
			experiences = experiences[:5]
		}
		parts = append(parts, fmt.Sprintf("  经历过: %s", strings.Join(experiences, ", ")))
	}
	if hasLife {
		parts = append(parts, "")
	}

	// 兴趣
	interests := mapStrSlice(memory, "interests")
	if len(interests) > 0 {
		if len(interests) > 5 {
			interests = interests[:5]
		}
		parts = append(parts, fmt.Sprintf("兴趣爱好: %s\n", strings.Join(interests, ", ")))
	}

	// 总结
	summary := mapStr(memory, "conversation_summary")
	if summary != "" {
		parts = append(parts, fmt.Sprintf("用户特点: %s\n", summary))
	}

	count := mapInt(memory, "conversation_count")
	parts = append(parts, fmt.Sprintf("（已与我对话 %d 次）", count))

	// 时间感知
	lastUpdated := mapStr(memory, "last_updated")
	if lastUpdated != "" {
		if lastDt, err := time.Parse("2006-01-02 15:04:05", lastUpdated); err == nil {
			daysAgo := int(time.Since(lastDt).Hours() / 24)
			switch {
			case daysAgo == 0:
				parts = append(parts, "（今天已经聊过，这是继续的对话）")
			case daysAgo == 1:
				parts = append(parts, "（昨天聊过，今天又来了）")
			case daysAgo <= 3:
				parts = append(parts, fmt.Sprintf("（%d天前聊过）", daysAgo))
			case daysAgo <= 7:
				parts = append(parts, "（差不多一周没来了，可以自然地表达重逢的亲切感）")
			case daysAgo <= 30:
				parts = append(parts, fmt.Sprintf("（有%d天没来了，算是好久不见，打个招呼吧）", daysAgo))
			default:
				parts = append(parts, fmt.Sprintf("（已经%d天没来了，很久没见了，要热情一些）", daysAgo))
			}
		}
	}

	parts = append(parts, "当用户问关于自己的问题时，直接用上面的信息回答，像朋友一样自然地说出来。")
	return strings.Join(parts, "\n")
}

// ---------- 缓存操作 ----------

func (m *UserMemoryManager) getFromCache(userID string) map[string]interface{} {
	m.cacheMu.RLock()
	defer m.cacheMu.RUnlock()
	c, ok := m.cache[userID]
	if !ok || time.Now().After(c.expires) {
		return nil
	}
	return copyMap(c.data)
}

func (m *UserMemoryManager) setCache(userID string, memory map[string]interface{}) {
	m.cacheMu.Lock()
	defer m.cacheMu.Unlock()
	m.cache[userID] = &cachedMemory{
		data:    copyMap(memory),
		expires: time.Now().Add(m.cacheTTL),
	}
}

func (m *UserMemoryManager) invalidateCache(userID string) {
	m.cacheMu.Lock()
	defer m.cacheMu.Unlock()
	delete(m.cache, userID)
}

// ---------- 数据库操作 ----------

func (m *UserMemoryManager) loadFromDB(userID string) (map[string]interface{}, error) {
	var raw string
	err := sqlite.GetDB().QueryRow(
		"SELECT memory_data FROM user_memories WHERE user_id = ?", userID,
	).Scan(&raw)
	if err == sql.ErrNoRows || raw == "" {
		return createEmptyMemory(userID), nil
	}
	if err != nil {
		return nil, err
	}
	out := make(map[string]interface{})
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return createEmptyMemory(userID), nil
	}
	if _, ok := out["user_id"]; !ok {
		out["user_id"] = userID
	}
	return out, nil
}

// ---------- 工具函数 ----------

func createEmptyMemory(userID string) map[string]interface{} {
	now := time.Now().Format("2006-01-02 15:04:05")
	return map[string]interface{}{
		"user_id":              userID,
		"user_name":            "朋友",
		"created_at":           now,
		"last_updated":         now,
		"conversation_count":   0,
		"basic_info":           map[string]interface{}{},
		"personality":          map[string]interface{}{"traits": []interface{}{}, "values": []interface{}{}, "communication_style": ""},
		"life_context":         map[string]interface{}{"relationships": map[string]interface{}{}, "concerns": []interface{}{}, "goals": []interface{}{}, "recent_events": []interface{}{}, "experiences": []interface{}{}},
		"interests":            []interface{}{},
		"tarot_summary":        map[string]interface{}{"total_readings": 0, "common_topics": []interface{}{}, "last_reading": map[string]interface{}{}},
		"conversation_summary": "",
		"meta":                 map[string]interface{}{"memory_extraction_count": 0, "last_extraction": nil},
		"preferences":          map[string]interface{}{"style": "balanced", "tone": "mixed", "proactive_enabled": true, "updated_at": nil},
	}
}

// deepMerge 深度合并 source 到 target（就地修改）。
// dict → 递归合并；list → 去重合并；其他 → 覆盖。
func deepMerge(target, source map[string]interface{}) {
	for key, srcVal := range source {
		tgtVal, exists := target[key]
		if !exists {
			target[key] = srcVal
			continue
		}
		tgtMap, tgtOk := tgtVal.(map[string]interface{})
		srcMap, srcOk := srcVal.(map[string]interface{})
		if tgtOk && srcOk {
			deepMerge(tgtMap, srcMap)
			continue
		}
		tgtSlice, tgtOk := toSlice(tgtVal)
		srcSlice, srcOk := toSlice(srcVal)
		if tgtOk && srcOk {
			seen := make(map[string]struct{})
			var merged []interface{}
			for _, item := range append(tgtSlice, srcSlice...) {
				s := fmt.Sprintf("%v", item)
				if _, dup := seen[s]; !dup {
					seen[s] = struct{}{}
					merged = append(merged, item)
				}
			}
			target[key] = merged
			continue
		}
		target[key] = srcVal
	}
}

func copyMap(m map[string]interface{}) map[string]interface{} {
	raw, _ := json.Marshal(m)
	out := make(map[string]interface{})
	_ = json.Unmarshal(raw, &out)
	return out
}

func toSlice(v interface{}) ([]interface{}, bool) {
	switch s := v.(type) {
	case []interface{}:
		return s, true
	case []string:
		out := make([]interface{}, len(s))
		for i, x := range s {
			out[i] = x
		}
		return out, true
	default:
		return nil, false
	}
}

func mapStr(m map[string]interface{}, key string) string {
	if m == nil {
		return ""
	}
	v, _ := m[key].(string)
	return v
}

func mapInt(m map[string]interface{}, key string) int {
	if m == nil {
		return 0
	}
	switch n := m[key].(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

func mapMap(m map[string]interface{}, key string) map[string]interface{} {
	if m == nil {
		return nil
	}
	sub, _ := m[key].(map[string]interface{})
	return sub
}

func mapStrSlice(m map[string]interface{}, key string) []string {
	if m == nil {
		return nil
	}
	switch v := m[key].(type) {
	case []string:
		return v
	case []interface{}:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}
