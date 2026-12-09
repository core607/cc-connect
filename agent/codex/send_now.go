package codex

// Local patch (2026-12-10): "send now" for busy sessions. Steers the running
// app-server turn; refuses (so the engine queues instead) when no turn is active.

import (
	"fmt"

	"github.com/chenhg5/cc-connect/core"
)

func (s *appServerSession) SendNow(prompt string, messageID string, images []core.ImageAttachment, files []core.FileAttachment) error {
	if !s.alive.Load() {
		return fmt.Errorf("session is closed")
	}
	if len(files) > 0 {
		prompt = core.AppendFileRefs(prompt, core.SaveFilesToDisk(s.workDir, messageID, files))
	}
	prompt, imagePaths, err := s.stageImages(prompt, images)
	if err != nil {
		return err
	}
	s.stateMu.Lock()
	activeTurn := s.currentTurn
	s.stateMu.Unlock()
	if activeTurn == "" {
		return fmt.Errorf("codex app-server: no active turn to steer")
	}
	threadID := s.CurrentSessionID()
	if threadID == "" {
		return fmt.Errorf("codex app-server thread id is empty")
	}
	input := []map[string]any{{"type": "text", "text": prompt, "text_elements": []any{}}}
	for _, path := range imagePaths {
		input = append(input, map[string]any{"type": "localImage", "path": path})
	}
	return s.steerTurn(threadID, activeTurn, input)
}

var _ core.SendNower = (*appServerSession)(nil)
