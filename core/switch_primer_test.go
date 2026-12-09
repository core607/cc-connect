package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSwitchPrimer(t *testing.T) {
	dir := t.TempDir()
	e := &Engine{dataDir: dir, name: "gemini"}
	os.MkdirAll(filepath.Join(dir, "primers"), 0o755)
	note := filepath.Join(dir, "primers", "gemini.json")
	os.WriteFile(note, []byte(`{"session_key":"weixin:dm:a","text":"PRIMER"}`), 0o644)

	other := &Message{SessionKey: "weixin:dm:b", Content: "hi"}
	e.applySwitchPrimer(other)
	if other.Content != "hi" {
		t.Fatalf("other session got primer: %q", other.Content)
	}
	m := &Message{SessionKey: "weixin:dm:a", Content: "hello"}
	e.applySwitchPrimer(m)
	if m.Content != "PRIMER\n\nhello" {
		t.Fatalf("got %q", m.Content)
	}
	if _, err := os.Stat(note); !os.IsNotExist(err) {
		t.Fatal("note not consumed")
	}
	m2 := &Message{SessionKey: "weixin:dm:a", Content: "again"}
	e.applySwitchPrimer(m2)
	if m2.Content != "again" {
		t.Fatalf("primer applied twice: %q", m2.Content)
	}
}
