package main

import (
	"fmt"
	"runtime/debug"
	"strings"
)

// versionString describes this build from its build info: the module version (from `go install
// ...@version`, or a pseudo-version stamped from the checkout), the VCS revision and time when
// known, and the Go version.
func versionString() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "confluence (unknown version)"
	}
	return formatVersion(bi)
}

func formatVersion(bi *debug.BuildInfo) string {
	v := bi.Main.Version
	if v == "" {
		v = "(devel)"
	}
	settings := make(map[string]string)
	for _, s := range bi.Settings {
		settings[s.Key] = s.Value
	}
	var extra []string
	if rev := settings["vcs.revision"]; rev != "" {
		if len(rev) > 12 {
			rev = rev[:12]
		}
		// Go 1.24+ stamps checkouts with a pseudo-version that already includes the revision.
		if !strings.Contains(v, rev) {
			if settings["vcs.modified"] == "true" {
				rev += "-dirty"
			}
			extra = append(extra, rev)
		}
	}
	if t := settings["vcs.time"]; t != "" {
		extra = append(extra, t)
	}
	extra = append(extra, bi.GoVersion)
	return fmt.Sprintf("confluence %s (%s)", v, strings.Join(extra, ", "))
}
