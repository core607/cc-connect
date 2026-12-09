package antigravity

// Local patch (2026-12-10): "send now" for busy sessions via native ACP mid-turn
// handover. Errors when no prompt is in flight, so the engine queues instead.

import "github.com/chenhg5/cc-connect/core"

func (s *agyACPSession) SendNow(prompt, messageID string, images []core.ImageAttachment, files []core.FileAttachment) error {
	return s.SendMidTurn(prompt, messageID, images, files)
}

var _ core.SendNower = (*agyACPSession)(nil)
