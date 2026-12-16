package internal

import "testing"

func stubVersion(t *testing.T, v string) {
	t.Helper()
	prev := Version
	Version = v
	t.Cleanup(func() { Version = prev })
}

func TestIsHomebrewPath(t *testing.T) {
	t.Parallel()
	yes := []string{"/opt/homebrew/bin/cpm", "/usr/local/Cellar/cpm/1/bin/cpm", "/home/linuxbrew/.linuxbrew/bin/cpm"}
	no := []string{"/Users/me/.local/bin/cpm", "/usr/local/bin/cpm"}
	for _, p := range yes {
		if !isHomebrewPath(p) {
			t.Errorf("isHomebrewPath(%q) = false, want true", p)
		}
	}
	for _, p := range no {
		if isHomebrewPath(p) {
			t.Errorf("isHomebrewPath(%q) = true, want false", p)
		}
	}
}
