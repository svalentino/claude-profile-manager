package internal

// Fork tripwire. This file exists only in the vendored fork (never upstream),
// so it cannot conflict with an upstream merge. It fails `go test` when an
// upstream change would reopen a path to the network or to new processes, so
// a review of the change cannot be skipped by accident.

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// allowedImporters lists, per sensitive package, the only non-test files
// (relative to the repo root, slash-separated) that may import it. Anything
// new needs a human decision: record the reason next to the entry.
var allowedImporters = map[string][]string{
	// No HTTP client or server anywhere: the update check and self-update were removed.
	"net/http": {},
	// git, security(1), the editor and `claude`.
	"os/exec": {
		"cmd/profiles.go", "internal/cloud.go", "internal/cmd_edit.go",
		"internal/cmd_login.go", "internal/doctor.go", "internal/keychain_darwin.go",
		"internal/runner.go",
	},
	// switching.go: syscall.Exec; terminal_*: isatty ioctl; cmd_uninstall.go
	// only compares errors with ENOTEMPTY/EEXIST.
	"syscall": {"cmd/switching.go", "internal/cmd_uninstall.go", "internal/terminal_darwin.go", "internal/terminal_linux.go"},
	"unsafe":  {"internal/terminal_darwin.go", "internal/terminal_linux.go"},
	// Nothing in the repo may use these at all.
	"net":             {},
	"net/rpc":         {},
	"net/smtp":        {},
	"net/url":         {},
	"plugin":          {},
	"crypto/tls":      {},
	"encoding/base64": {},
	"compress/gzip":   {},
	"archive/tar":     {},
	"archive/zip":     {},
	"os/signal":       {},
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

// TestForkHasNoReleaseLookup fails if code that asks GitHub for releases or
// downloads binaries reappears (the update check and self-update were deleted).
func TestForkHasNoReleaseLookup(t *testing.T) {
	root := repoRoot(t)
	banned := []string{"api.github.com", "releases/latest", "browser_download_url", "checksums.txt"}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "vendor" || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, b := range banned {
			if strings.Contains(string(data), b) {
				rel, _ := filepath.Rel(root, path)
				t.Errorf("%s contains %q: a release lookup or binary download was added back", rel, b)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestForkSensitiveImports parses the imports of every non-test Go file in the
// module and in vendor/ and compares them with the allow-list above.
func TestForkSensitiveImports(t *testing.T) {
	root := repoRoot(t)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Errorf("%s: %v", rel, err)
			return nil
		}
		for _, imp := range file.Imports {
			pkg, _ := strconv.Unquote(imp.Path.Value)
			allowed, watched := allowedImporters[pkg]
			if !watched {
				continue
			}
			if strings.HasPrefix(rel, "vendor/") {
				// Vendored code is held to the same rule, except the audited
				// pflag IP types (net) and mousetrap/cobra Windows code.
				if rel == "vendor/github.com/inconshreveable/mousetrap/trap_windows.go" ||
					(pkg == "net" && strings.HasPrefix(rel, "vendor/github.com/spf13/pflag/")) {
					continue
				}
				if pkg == "encoding/base64" && rel == "vendor/github.com/spf13/pflag/bytes.go" {
					continue
				}
			}
			ok := false
			for _, a := range allowed {
				ok = ok || a == rel
			}
			if !ok {
				t.Errorf("%s imports %q, which is not on the fork allow-list.\n"+
					"Read the change, then update allowedImporters with the reason.", rel, pkg)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
