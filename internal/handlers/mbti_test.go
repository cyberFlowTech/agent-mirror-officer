package handlers

import "testing"

func TestNormalizeMBTI(t *testing.T) {
	got := normalizeMBTI("我是 intj")
	if got != "INTJ" {
		t.Fatalf("normalizeMBTI got %s, want INTJ", got)
	}
}

func TestMBTIIntentDetection(t *testing.T) {
	if !isMBTISetIntent("我的MBTI是ENFP") {
		t.Fatalf("expected set intent")
	}
	if !isMBTIQueryIntent("我是什么mbti") {
		t.Fatalf("expected query intent")
	}
	if isMBTIQueryIntent("给我讲讲mbti理论") {
		t.Fatalf("did not expect personal query intent")
	}
}

