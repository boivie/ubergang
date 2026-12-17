// Package version is the version of the ubergang binary.
package version

import "runtime/debug"

// Set by the release build, see .goreleaser.yaml and Dockerfile.
var (
	Version   = "dev"
	gitCommit = ""
	buildDate = ""
)

// BuildInfo returns the commit and date, falling back to what the Go
// toolchain recorded for builds that don't set them, such as "go build".
func BuildInfo() (commit, date string) {
	c, d := gitCommit, buildDate
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			switch {
			case s.Key == "vcs.revision" && c == "":
				c = s.Value
			case s.Key == "vcs.time" && d == "":
				d = s.Value
			}
		}
	}
	return c, d
}

// String is the version with the short commit and date, such as
// "1.2.0 (0123456789ab, 2026-12-17T10:00:00Z)".
func String() string {
	c, d := BuildInfo()
	s := Version
	if c != "" {
		if len(c) > 12 {
			c = c[:12]
		}
		s += " (" + c
		if d != "" {
			s += ", " + d
		}
		s += ")"
	}
	return s
}
