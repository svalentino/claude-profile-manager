package internal

// Banner is the ASCII art shown by `cpm version` and the root help.
const Banner = `
   _____ ____  __  __
  / ____|  _ \|  \/  |
 | |    | |_) | \  / |
 | |    |  __/| |\/| |
 | |____| |   | |  | |
  \_____|_|   |_|  |_|
  Claude Profile Manager
`

// VersionReport is the result of `cpm version`.
type VersionReport struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
}

// VersionInfo returns this build's version and commit.
func VersionInfo() VersionReport {
	return VersionReport{Version: Version, Commit: Commit}
}

// PrintVersion prints the banner, version and commit.
func (a *App) PrintVersion(r VersionReport) {
	a.out(Banner)
	a.outf("  Version: %s\n  Commit:  %s\n", r.Version, r.Commit)
}
