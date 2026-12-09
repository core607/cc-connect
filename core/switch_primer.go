package core

// Local patch (2026-12-10): one-shot "switch primer".
//
// An external tool (cc-use) that hands a chat over to another project drops a
// note at <data_dir>/primers/<project>.json:
//
//	{"session_key": "weixin:dm:...", "text": "..."}
//
// The next ordinary (non-command) message on that session key gets the text
// prepended before it reaches the agent, and the note is deleted. Hooks and
// the chat log still see the owner's original message, because they run
// before this point. No timers: the primer always arrives together with the
// first message, never before or after it.

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type switchPrimer struct {
	SessionKey string `json:"session_key"`
	Text       string `json:"text"`
}

// switchPrimerMaxAge drops notes nobody used, e.g. left behind by a switch
// whose first message never came.
const switchPrimerMaxAge = 7 * 24 * time.Hour

func (e *Engine) applySwitchPrimer(msg *Message) {
	if e.dataDir == "" || e.name == "" || msg == nil {
		return
	}
	path := filepath.Join(e.dataDir, "primers", e.name+".json")
	info, err := os.Stat(path)
	if err != nil {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var p switchPrimer
	if err := json.Unmarshal(data, &p); err != nil || strings.TrimSpace(p.Text) == "" {
		slog.Warn("switch primer: unreadable note, removed", "path", path, "err", err)
		_ = os.Remove(path)
		return
	}
	if p.SessionKey != "" && p.SessionKey != msg.SessionKey {
		return
	}
	// Claim it: only the goroutine whose rename succeeds uses the note.
	claimed := path + ".used"
	if err := os.Rename(path, claimed); err != nil {
		return
	}
	_ = os.Remove(claimed)
	if time.Since(info.ModTime()) > switchPrimerMaxAge {
		slog.Info("switch primer: stale note dropped", "project", e.name)
		return
	}
	slog.Info("switch primer: attached to first message", "project", e.name, "session", msg.SessionKey)
	msg.Content = strings.TrimSpace(p.Text) + "\n\n" + msg.Content
}
