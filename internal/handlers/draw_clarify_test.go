package handlers

import (
	"testing"
	"time"
)

func TestNeedsDrawClarification(t *testing.T) {
	cases := []struct {
		name   string
		prompt string
		want   bool
	}{
		{name: "empty", prompt: "", want: true},
		{name: "generic draw", prompt: "请帮我画一张图", want: true},
		{name: "casual draw", prompt: "随便画", want: true},
		{name: "specific prompt", prompt: "雨夜霓虹街头的黑猫侦探，电影感构图", want: false},
		{name: "specific short noun", prompt: "海边黄昏少女", want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := needsDrawClarification(tc.prompt)
			if got != tc.want {
				t.Fatalf("needsDrawClarification(%q)=%v, want %v", tc.prompt, got, tc.want)
			}
		})
	}
}

func TestIsDrawCancelPhrase(t *testing.T) {
	cases := []struct {
		text string
		want bool
	}{
		{text: "取消", want: true},
		{text: "算了", want: true},
		{text: "cancel", want: true},
		{text: "继续画", want: false},
	}

	for _, tc := range cases {
		got := isDrawCancelPhrase(tc.text)
		if got != tc.want {
			t.Fatalf("isDrawCancelPhrase(%q)=%v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestDrawClarifyStoreLifecycle(t *testing.T) {
	store := newDrawClarifyStore(20 * time.Millisecond)
	chatID := "chat_1"
	userID := "user_1"

	store.set(chatID, userID)
	if !store.has(chatID, userID) {
		t.Fatalf("expected pending state after set")
	}

	store.clear(chatID, userID)
	if store.has(chatID, userID) {
		t.Fatalf("expected pending state cleared")
	}
}

func TestDrawClarifyStoreExpires(t *testing.T) {
	store := newDrawClarifyStore(5 * time.Millisecond)
	chatID := "chat_2"
	userID := "user_2"

	store.set(chatID, userID)
	time.Sleep(12 * time.Millisecond)

	if store.has(chatID, userID) {
		t.Fatalf("expected pending state expired")
	}
}
