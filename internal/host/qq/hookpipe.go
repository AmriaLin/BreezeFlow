package qq

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// HookPipeBase is the human-readable prefix; the actual named pipe adds a
// random per-process token so the endpoint cannot be predicted or squatted.
const HookPipeBase = "breezeflow"

// hookPipeDir must match the path the injected C module reads, which derives it
// from the process TEMP environment variable (not GetTempPath).
func hookPipeDir() string {
	tmp := os.Getenv("TEMP")
	if tmp == "" {
		tmp = os.TempDir()
	}
	return filepath.Join(tmp, "breezeflow-hook")
}

func hookPipeFile(pid uint32) string {
	return filepath.Join(hookPipeDir(), fmt.Sprintf("pipe-%d.name", pid))
}

// PrepareHookPipe creates the per-PID random pipe name and publishes it where
// the injected module reads it. It must run before the DLL starts its pipe thread.
func PrepareHookPipe(pid uint32) (string, error) {
	token := make([]byte, 16)
	if _, err := rand.Read(token); err != nil {
		return "", fmt.Errorf("qq: pipe token: %w", err)
	}
	name := fmt.Sprintf("%s.%d.%s", HookPipeBase, pid, hex.EncodeToString(token))
	if err := os.MkdirAll(hookPipeDir(), 0o700); err != nil {
		return "", fmt.Errorf("qq: create hook pipe dir: %w", err)
	}
	path := hookPipeFile(pid)
	if err := os.WriteFile(path, []byte(name), 0o600); err != nil {
		return "", fmt.Errorf("qq: write hook pipe name: %w", err)
	}
	return name, nil
}

// HookPipeName returns the negotiated pipe name for pid.
func HookPipeName(pid uint32) (string, error) {
	b, err := os.ReadFile(hookPipeFile(pid))
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(string(b))
	if !strings.HasPrefix(name, HookPipeBase+".") || len(name) < len(HookPipeBase)+8 {
		return "", fmt.Errorf("qq: invalid hook pipe name for pid %d", pid)
	}
	if i := strings.LastIndex(name, "."); i <= 0 || i >= len(name)-1 {
		return "", fmt.Errorf("qq: hook pipe name missing token for pid %d", pid)
	}
	return name, nil
}

func removeHookPipeFile(pid uint32) {
	_ = os.Remove(hookPipeFile(pid))
}
