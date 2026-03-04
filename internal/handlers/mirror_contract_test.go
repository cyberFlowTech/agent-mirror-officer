package handlers

import (
	"strings"
	"testing"
)

func TestValidateMirrorV2OutputComplete(t *testing.T) {
	text := `
反例提醒：若监管窗口突然收紧，本次类比可能失效。
成功概率区间：45%-60%
可验证假设卡（7天）：
- 假设：新入口可提升转化
- 指标：注册转化率
- 阈值：>= 12%
- 止损线：< 8%
建议下一步（MVA）：先灰度 10% 流量。
`
	missing := ValidateMirrorV2Output(text)
	if len(missing) != 0 {
		t.Fatalf("expected no missing fields, got %v", missing)
	}
}

func TestValidateMirrorV2OutputMissingFields(t *testing.T) {
	text := `
1) 历史案例摘要：...
2) 成败关键因素：...
3) 可迁移原则：...
4) 风险预警：...
`
	missing := ValidateMirrorV2Output(text)
	want := []string{"反例提醒", "成功概率区间", "可验证假设卡", "建议下一步（MVA）"}
	if len(missing) != len(want) {
		t.Fatalf("expected %d missing fields, got %d (%v)", len(want), len(missing), missing)
	}
	for i := range want {
		if missing[i] != want[i] {
			t.Fatalf("missing[%d]=%s, want %s", i, missing[i], want[i])
		}
	}
}

func TestBuildMirrorRepairInstruction(t *testing.T) {
	topic := "我们是否应先做增长还是先补稳定性？"
	draft := "这是一个初稿。"
	missing := []string{"成功概率区间", "建议下一步（MVA）"}

	instruction := buildMirrorRepairInstruction(topic, draft, missing)
	if !strings.Contains(instruction, "成功概率区间、建议下一步（MVA）") {
		t.Fatalf("expected missing fields in instruction, got: %s", instruction)
	}
	if !strings.Contains(instruction, topic) {
		t.Fatalf("expected topic in instruction")
	}
	if !strings.Contains(instruction, draft) {
		t.Fatalf("expected draft in instruction")
	}
}

