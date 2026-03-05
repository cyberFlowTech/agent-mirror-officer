package intent

import "testing"

func TestDetect_MultiSkillRouting(t *testing.T) {
	r := NewRouter("", "")
	cases := []struct {
		name   string
		input  string
		intent string
	}{
		{
			name:   "mirror keyword",
			input:  "这个战略路线要不要调整",
			intent: "mirror",
		},
		{
			name:   "photo analysis",
			input:  "这张夜景人像帮我分析一下构图和曝光",
			intent: "photo",
		},
		{
			name:   "photo params priority over analysis",
			input:  "夜景人像请给我参数建议，快门和ISO怎么设",
			intent: "photoparams",
		},
		{
			name:   "photo plan priority over params",
			input:  "帮我做个拍摄计划和参数清单，今晚街拍",
			intent: "photoplan",
		},
		{
			name:   "mirror roast",
			input:  "从历史镜像角度帮我找盲点",
			intent: "roast",
		},
		{
			name:   "mirror duel",
			input:  "这个战略做A/B路线对比，先做哪个",
			intent: "duel",
		},
		{
			name:   "fallback chat",
			input:  "今天天气不错",
			intent: "chat",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got, err := r.Detect(tc.input)
			if err != nil {
				t.Fatalf("Detect() error: %v", err)
			}
			if got == nil {
				t.Fatalf("Detect() got nil result")
			}
			if got.Intent != tc.intent {
				t.Fatalf("Detect() intent = %s, want %s", got.Intent, tc.intent)
			}
		})
	}
}

