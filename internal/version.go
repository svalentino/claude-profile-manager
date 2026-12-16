package internal

import (
	"os"
	"strings"
)

// Set via ldflags at build time
var (
	Version = "dev"
	Commit  = "unknown"
)

// executablePath is overridden in tests.
var executablePath = os.Executable

// isHomebrewPath reports whether a binary lives inside a Homebrew prefix, in
// which case Homebrew should manage upgrades.
func isHomebrewPath(path string) bool {
	return strings.Contains(path, "/Cellar/") || strings.Contains(path, "/homebrew/") || strings.Contains(path, "/linuxbrew/")
}
