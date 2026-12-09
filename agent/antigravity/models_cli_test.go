package antigravity

import "testing"

func TestParseCLIModels(t *testing.T) {
	out := []byte("Fetching available models...\ngemini-4-neon-high\tGemini 4 Neon (High)\nclaude-opus-5-5-high\tClaude Opus 5.5 (High)\n\n")
	got := parseCLIModels(out)
	if len(got) != 2 || got[0].Name != "gemini-4-neon-high" || got[1].Desc != "Claude Opus 5.5 (High)" {
		t.Fatalf("got %+v", got)
	}
}
