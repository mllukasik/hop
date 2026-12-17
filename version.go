package main

import (
	"runtime/debug"
	"strings"
)

// version is set by GoReleaser: -ldflags "-X main.version=..."
var version = ""

// buildVersion picks the version to show in hop --version: the one
// GoReleaser stamped in, else the module version recorded by
// "go install ...@vX.Y.Z", else "dev".
func buildVersion(ldflags string, info *debug.BuildInfo) string {
	if ldflags != "" {
		return ldflags
	}
	if info != nil && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return "dev"
}
