package claudecode

// Local patch (2026-12-10): "send now" for busy sessions. Claude Code reads
// stream-json input while a turn runs and folds the message into it, the same
// path /ps uses.

import "github.com/chenhg5/cc-connect/core"

func (cs *claudeSession) SendNow(prompt string, messageID string, images []core.ImageAttachment, files []core.FileAttachment) error {
	return cs.Send(prompt, messageID, images, files)
}

var _ core.SendNower = (*claudeSession)(nil)
