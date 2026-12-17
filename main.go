// hop - Handy Operations Picker.
//
// main only wires the real world together: config file, OS and terminal.
// The logic lives in internal/core (pure) and internal/shell (effects).
package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"github.com/mllukasik/hop/internal/shell/cli"
	"github.com/mllukasik/hop/internal/shell/system"
	"github.com/mllukasik/hop/internal/shell/tui"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	path, err := system.ConfigPath()
	if err != nil {
		return fail(err)
	}
	app := &cli.App{
		ConfigPath: path,
		Version:    buildVersion(version, buildInfo()),
		Prompter:   tui.Prompter{},
		Stdout:     os.Stdout,
		Stderr:     os.Stderr,
	}
	cfg, abs, err := system.LoadConfig(path)
	if err != nil {
		app.ConfigErr = err
	} else {
		app.Config, app.ConfigPath = cfg, abs
	}
	app.System = system.OS{ConfigPath: app.ConfigPath}
	return app.Run(args)
}

func fail(err error) int {
	_, _ = fmt.Fprintln(os.Stderr, "hop:", err)
	return 1
}

func buildInfo() *debug.BuildInfo {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return nil
	}
	return info
}
