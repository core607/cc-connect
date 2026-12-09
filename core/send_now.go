package core

// Local patch (2026-12-10): "send now" by default.
//
// When a message arrives while its session is busy, upstream queues it until
// the running turn ends (only /ps injects mid-turn). Here an ordinary message
// goes straight into the running turn when the agent session supports it
// (SendNower: Claude Code, agy ACP, Codex app-server). Anything that can't be
// delivered that way falls back to the normal queue. Set CC_SEND_NOW=0 in the
// daemon environment to restore upstream behaviour.

import (
	"log/slog"
	"os"
)

func sendNowEnabled() bool {
	v := os.Getenv("CC_SEND_NOW")
	return v != "0" && v != "false" && v != "off"
}

// trySendNow reports whether msg was delivered into the running turn.
func (e *Engine) trySendNow(msg *Message, session *Session, interactiveKey string) bool {
	if !sendNowEnabled() || msg == nil || session == nil || !session.Busy() {
		return false
	}
	e.interactiveMu.Lock()
	st, ok := e.interactiveStates[interactiveKey]
	e.interactiveMu.Unlock()
	if !ok || st == nil {
		return false
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.stopped || st.agentSession == nil || !st.agentSession.Alive() {
		return false
	}
	// Earlier messages are already waiting: keep the order, queue this one too.
	if len(st.pendingMessages) > 0 {
		return false
	}
	if st.busySession != nil && st.busySession != session {
		return false
	}
	sender, ok := st.agentSession.(SendNower)
	if !ok {
		return false
	}
	if e.isStaleUserMessageLocked(st, msg.UserMessageTimeMs) {
		return false
	}
	if err := sender.SendNow(msg.Content, msg.MessageID, msg.Images, msg.Files); err != nil {
		slog.Info("send-now: falling back to queue", "session", msg.SessionKey, "err", err)
		return false
	}
	session.AddHistory("user", msg.Content)
	if st.busySession != nil {
		st.busySession.TouchUserActivity()
	}
	slog.Info("send-now: delivered into running turn", "session", msg.SessionKey, "msg_id", msg.MessageID)
	return true
}
