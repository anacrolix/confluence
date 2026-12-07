package main

import (
	"runtime/debug"
	"testing"
)

func TestFormatVersion(t *testing.T) {
	for _, tc := range []struct {
		name string
		bi   *debug.BuildInfo
		want string
	}{
		{
			name: "go install at version",
			bi: &debug.BuildInfo{
				GoVersion: "go1.27.4",
				Main:      debug.Module{Version: "v1.17.0"},
			},
			want: "confluence v1.17.0 (go1.27.4)",
		},
		{
			name: "dirty checkout",
			bi: &debug.BuildInfo{
				GoVersion: "go1.27.4",
				Main:      debug.Module{Version: "(devel)"},
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: "610c5de0123456789abcdef0123456789abcdef0"},
					{Key: "vcs.time", Value: "2026-12-07T00:00:00Z"},
					{Key: "vcs.modified", Value: "true"},
				},
			},
			want: "confluence (devel) (610c5de01234-dirty, 2026-12-07T00:00:00Z, go1.27.4)",
		},
		{
			name: "checkout stamped with pseudo-version",
			bi: &debug.BuildInfo{
				GoVersion: "go1.27.4",
				Main:      debug.Module{Version: "v1.17.1-0.20261207232312-610c5dec14c7"},
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: "610c5dec14c7a1b2c3d4e5f60718293a4b5c6d7e"},
					{Key: "vcs.time", Value: "2026-12-07T23:23:12Z"},
					{Key: "vcs.modified", Value: "false"},
				},
			},
			want: "confluence v1.17.1-0.20261207232312-610c5dec14c7 (2026-12-07T23:23:12Z, go1.27.4)",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := formatVersion(tc.bi); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
