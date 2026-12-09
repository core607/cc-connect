package core

import (
	"errors"
	"testing"
)

type sendNowSession struct {
	stubAgentSession
	got []string
	err error
}

func (s *sendNowSession) SendNow(p string, _ string, _ []ImageAttachment, _ []FileAttachment) error {
	if s.err != nil {
		return s.err
	}
	s.got = append(s.got, p)
	return nil
}

func TestTrySendNow(t *testing.T) {
	e := &Engine{interactiveStates: map[string]*interactiveState{}}
	sm := NewSessionManager("")
	sess := sm.GetOrCreateActive("k")
	msg := &Message{SessionKey: "k", Content: "hi"}

	// Idle session: never injects.
	if e.trySendNow(msg, sess, "k") {
		t.Fatal("injected into idle session")
	}
	if _, ok := sess.TryLock(); !ok {
		t.Fatal("lock")
	}

	// Busy, agent without SendNow: queue.
	e.interactiveStates["k"] = &interactiveState{agentSession: &stubAgentSession{}, busySession: sess}
	if e.trySendNow(msg, sess, "k") {
		t.Fatal("plain session should queue")
	}

	// Busy, capable agent: delivered and recorded.
	s := &sendNowSession{}
	e.interactiveStates["k"] = &interactiveState{agentSession: s, busySession: sess}
	if !e.trySendNow(msg, sess, "k") || len(s.got) != 1 {
		t.Fatal("not delivered")
	}
	if h := sess.GetHistory(0); len(h) == 0 || h[len(h)-1].Content != "hi" {
		t.Fatalf("history not recorded: %+v", h)
	}

	// Earlier queued messages keep their order.
	e.interactiveStates["k"].pendingMessages = []queuedMessage{{content: "older"}}
	if e.trySendNow(msg, sess, "k") {
		t.Fatal("jumped the queue")
	}
	e.interactiveStates["k"].pendingMessages = nil

	// Agent refuses: fall back to queue.
	s.err = errors.New("no active turn")
	if e.trySendNow(msg, sess, "k") {
		t.Fatal("refusal should queue")
	}

	// Switch off.
	s.err = nil
	t.Setenv("CC_SEND_NOW", "0")
	if e.trySendNow(msg, sess, "k") {
		t.Fatal("disabled but injected")
	}
}
