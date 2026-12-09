package antigravity

// Local patch (2026-12-10): list models from `agy models` so the /model menu
// shows what the installed CLI really offers instead of a stale built-in list.

import (
	"bufio"
	"bytes"
	"context"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/chenhg5/cc-connect/core"
)

const cliModelsTTL = 10 * time.Minute

var cliModelsCache struct {
	sync.Mutex
	at     time.Time
	models []core.ModelOption
}

// parseCLIModels reads "<id>\t<display name>" lines; anything else is skipped.
func parseCLIModels(out []byte) []core.ModelOption {
	var models []core.ModelOption
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		id, desc, ok := strings.Cut(strings.TrimSpace(sc.Text()), "\t")
		id = strings.TrimSpace(id)
		if !ok || id == "" || strings.ContainsAny(id, " :") {
			continue
		}
		models = append(models, core.ModelOption{Name: id, Desc: strings.TrimSpace(desc)})
	}
	return models
}

func (a *Agent) fetchModelsFromCLI(ctx context.Context) []core.ModelOption {
	cliModelsCache.Lock()
	defer cliModelsCache.Unlock()
	if len(cliModelsCache.models) > 0 && time.Since(cliModelsCache.at) < cliModelsTTL {
		return cliModelsCache.models
	}
	a.mu.RLock()
	bin, extra, env := a.cmd, append([]string{}, a.cliExtraArgs...), append([]string{}, a.configEnv...)
	a.mu.RUnlock()
	if bin == "" {
		bin = "agy"
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, append(extra, "models")...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.Output()
	if err != nil {
		slog.Debug("antigravity: agy models failed", "error", err)
		return nil
	}
	models := parseCLIModels(out)
	if len(models) > 0 {
		cliModelsCache.at, cliModelsCache.models = time.Now(), models
	}
	return models
}
