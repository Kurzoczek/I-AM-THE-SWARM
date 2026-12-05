package main

import (
	"strings"
	"testing"
)

func TestAddChatResponseLanguage(t *testing.T) {
	body := map[string]any{
		"messages": []any{
			map[string]any{"role": "system", "content": "Existing instruction"},
			map[string]any{"role": "user", "content": "Hello"},
		},
		"swarm": map[string]any{"lang": "pl"},
	}

	addChatResponseLanguage(body, "en")

	messages := body["messages"].([]any)
	system := messages[0].(map[string]any)
	text, _ := system["content"].(string)
	for _, value := range []string{"Polish", "explicitly asks"} {
		if !strings.Contains(text, value) {
			t.Fatalf("response-language instruction missing %q: %q", value, text)
		}
	}
	if strings.Contains(text, "Answer in English") {
		t.Fatalf("unexpected response-language instruction: %q", text)
	}
	if text[len(text)-len("Existing instruction"):] != "Existing instruction" {
		t.Fatalf("existing system instruction was replaced: %q", text)
	}
}
