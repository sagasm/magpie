package agent

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/yetone/magpie/internal/testenv"
)

// 配置路径: an agent magpie can't find on its own is found when the user
// points it at a program on this computer (settings' AgentBins, the Agents
// page's 配置路径), and magpie looks for it again — finds nothing — when the
// path is cleared. The path is this computer's (a KeepOwn field), read by
// ownBin ahead of the names magpie looks for on PATH.
func TestSetBinPointsAgentAtItsProgram(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("PATH", t.TempDir()) // nothing magpie can find on its own

	dir := filepath.Join(home, "mine")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	name := "magpie-test-setbin"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	prog := filepath.Join(dir, name)
	testenv.Program(t, prog, "#!/bin/sh\n")

	a := &Agent{ID: "setbin-demo", Name: "SetBin demo", Bin: "magpie-test-setbin-absent"}
	if got := a.ownBin(); got != "" {
		t.Fatalf("found with nothing installed: %q", got)
	}

	// the user sets a path for it (the Agents page's 配置路径)
	if err := SetBin(a.ID, prog); err != nil {
		t.Fatal(err)
	}
	if got := a.ownBin(); got != prog {
		t.Fatalf("ownBin after SetBin = %q, want %q", got, prog)
	}
	if !a.Detected() {
		t.Fatal("an agent with a program set for it is not detected")
	}

	// clearing the path takes it back: magpie looks for it again, finds nothing
	if err := SetBin(a.ID, ""); err != nil {
		t.Fatal(err)
	}
	if got := a.ownBin(); got != "" {
		t.Fatalf("still found after clearing the path: %q", got)
	}
}