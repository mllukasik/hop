// Package system is the part of the shell that touches the OS: the config
// file, the terminal, the environment and replacing the process.
package system

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/mllukasik/hop/internal/core"
)

// ConfigPath returns $HOP_CONFIG or ~/.hop/config.yml.
func ConfigPath() (string, error) {
	if p := os.Getenv("HOP_CONFIG"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".hop", "config.yml"), nil
}

// LoadConfig reads the file at path, parses it and returns its absolute path.
func LoadConfig(path string) (*core.Config, string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, "", fmt.Errorf("config not found: %s (start from examples/config.yml)", path)
	}
	if err != nil {
		return nil, "", err
	}
	cfg, err := core.Parse(data)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", path, err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, "", err
	}
	return cfg, abs, nil
}

// OS is the real system, as seen by the CLI.
type OS struct {
	ConfigPath string // absolute path of the loaded config
}

// Env collects what core.Build needs to know about the outside world.
func (s OS) Env() core.Env {
	home, _ := os.UserHomeDir()
	return core.Env{
		ConfigDir: filepath.Dir(s.ConfigPath),
		Home:      home,
		Euid:      os.Geteuid(),
		Base:      os.Environ(),
	}
}

// Interactive reports whether we can draw the TUI: stdin (keys) and
// stderr (where the TUI draws) must both be terminals.
func (OS) Interactive() bool { return interactive(os.Stdin, os.Stderr) }

func interactive(files ...*os.File) bool {
	for _, f := range files {
		st, err := f.Stat()
		if err != nil || st.Mode()&os.ModeCharDevice == 0 {
			return false
		}
	}
	return true
}

// Exec replaces the hop process with the invocation. On success it never
// returns: the command owns the terminal and its exit code goes straight
// back to the shell.
func (OS) Exec(inv core.Invocation) error {
	if inv.Script != "" {
		if _, err := os.Stat(inv.Script); err != nil {
			return fmt.Errorf("script: %w", err)
		}
	}
	bin, err := exec.LookPath(inv.Argv[0])
	if err == nil {
		err = syscall.Exec(bin, inv.Argv, inv.Env)
	}
	if errors.Is(err, os.ErrPermission) && inv.Script != "" {
		return fmt.Errorf("%s: permission denied (chmod +x %s?)", inv.Script, inv.Script)
	}
	return fmt.Errorf("%s: %w", inv.Argv[0], err)
}
