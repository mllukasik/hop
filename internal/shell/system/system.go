// Package system is the part of the shell that touches the OS: the config
// file, the terminal, the environment and replacing the process.
package system

import (
	"os"

	"github.com/mllukasik/hop/internal/core"
)

// ConfigPath returns $HOP_CONFIG or ~/.hop/config.yml.
func ConfigPath() (string, error) { return "", nil }

// LoadConfig reads the file at path, parses it and returns its absolute path.
func LoadConfig(path string) (*core.Config, string, error) { return nil, "", nil }

// OS is the real system, as seen by the CLI.
type OS struct {
	ConfigPath string // absolute path of the loaded config
}

// Env collects what core.Build needs to know about the outside world.
func (s OS) Env() core.Env { return core.Env{} }

// Interactive reports whether we can draw the TUI.
func (OS) Interactive() bool { return interactive(os.Stdin, os.Stderr) }

func interactive(files ...*os.File) bool { return true }

// Exec replaces the hop process with the invocation.
func (OS) Exec(inv core.Invocation) error { return nil }
