package main

import "runtime/debug"

// version is set by GoReleaser: -ldflags "-X main.version=..."
var version = ""

// buildVersion picks the version to show in hop --version.
func buildVersion(ldflags string, info *debug.BuildInfo) string { return "" }
