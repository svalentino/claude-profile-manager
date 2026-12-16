package cmd

// Fork-only test (new file, so it cannot conflict with an upstream merge):
// the self-update command was removed, not disabled.

import (
	"bytes"
	"testing"

	"github.com/jakubkontra/cpm/internal"
)

func TestUpgradeCommandIsRemoved(t *testing.T) {
	for _, c := range NewRoot().Commands() {
		if c.Name() == "upgrade" {
			t.Fatal("cpm upgrade is registered again; it downloads and installs a prebuilt binary")
		}
	}
	root := NewRoot()
	root.SetArgs([]string{"upgrade", "--config", t.TempDir() + "/config.toml"})
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	if got := internal.ExitCode(run(root)); got != internal.ExitUsage {
		t.Fatalf("cpm upgrade exit %d, want %d (unknown command)", got, internal.ExitUsage)
	}
}
