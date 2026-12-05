package main

import (
	"testing"
	"time"
)

func TestFilterSensitiveData(t *testing.T) {
	input := "password=admin123 email=a@example.com phone=123456789 PESEL=90010112345 IP=10.0.0.2"
	filtered, found := filterSensitiveData(input)
	for _, value := range []string{"password=", "a@example.com", "123456789", "90010112345", "10.0.0.2"} {
		if containsText(filtered, value) {
			t.Fatalf("sensitive value was not redacted: %q", value)
		}
	}
	if len(found) == 0 {
		t.Fatal("sensitive data categories were not reported")
	}
}

func containsText(text, value string) bool {
	return len(value) > 0 && len(text) >= len(value) && (text == value || containsSubstring(text, value))
}

func containsSubstring(text, value string) bool {
	for i := 0; i+len(value) <= len(text); i++ {
		if text[i:i+len(value)] == value {
			return true
		}
	}
	return false
}

func TestRAGMergeAndDeletion(t *testing.T) {
	a := newState("A")
	b := newState("B")
	a.RAG = map[string]*RAGEntry{}
	b.RAG = map[string]*RAGEntry{"r1": {ID: "r1", Text: "test", Created: 10}}
	a.mergeFrom(b)
	if a.RAG["r1"] == nil {
		t.Fatal("RAG entry was not replicated")
	}
	a.RAGDeleted = map[string]time.Time{"r1": time.Unix(20, 0)}
	b.RAG = map[string]*RAGEntry{"r1": {ID: "r1", Text: "test", Created: 10}}
	a.mergeFrom(b)
	if a.RAG["r1"] != nil {
		t.Fatal("deleted RAG entry was restored")
	}
}

func TestFilterKeepsOrdinaryNumbers(t *testing.T) {
	filtered, _ := filterSensitiveData("model ma 4096 tokenów kontekstu i 1048576 bajtów")
	if filtered != "model ma 4096 tokenów kontekstu i 1048576 bajtów" {
		t.Fatalf("ordinary numbers were redacted: %q", filtered)
	}
	filtered, _ = filterSensitiveData("zadzwoń: +48 601 234 567")
	if containsText(filtered, "601 234 567") {
		t.Fatalf("phone number was not redacted: %q", filtered)
	}
}

func TestFilterCredentialsInManyLanguages(t *testing.T) {
	for _, in := range []string{"hasło: tajne123", "Hasło=tajne123", "contraseña: tajne123", "mot de passe: tajne123", "пароль: tajne123", "密码: tajne123", "klucz roju: tajne123"} {
		if out, _ := filterSensitiveData(in); containsText(out, "tajne123") {
			t.Fatalf("credential not redacted in %q → %q", in, out)
		}
	}
}
