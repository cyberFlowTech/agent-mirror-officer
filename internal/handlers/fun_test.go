package handlers

import (
	"strings"
	"testing"
)

func TestParsePlayModeWithPayload(t *testing.T) {
	mode, payload := parsePlayMode("/play tempo 现金流只够3个月")
	if mode != "tempo" {
		t.Fatalf("mode=%s, want tempo", mode)
	}
	if payload != "现金流只够3个月" {
		t.Fatalf("payload=%s", payload)
	}
}

func TestBuildTempoSuggestionFastPath(t *testing.T) {
	out := buildTempoSuggestion("现金流只够2个月，窗口期很短")
	if !strings.Contains(out, "该快") {
		t.Fatalf("expected fast tempo suggestion, got: %s", out)
	}
}

func TestBuildWagerStatementRefactorPath(t *testing.T) {
	out := buildWagerStatement("全量重构平台架构")
	if !strings.Contains(out, "35%-50%") {
		t.Fatalf("expected conservative win range, got: %s", out)
	}
	if !strings.Contains(out, "不建议一次性重注") {
		t.Fatalf("expected risk warning, got: %s", out)
	}
}

