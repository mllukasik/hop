// Package system is the part of the shell that touches the OS:
// reading the config file, looking at the terminal and environment,
// and replacing the process with the chosen command.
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

// LoadConfig reads the file at path and hands it to core.Parse.
// It returns the absolute path as well, for help texts and script paths.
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

// Env collects what core.Build needs to know about the outside world.
func Env(configPath string) core.Env {
	home, _ := os.UserHomeDir()
	return core.Env{
		ConfigDir: filepath.Dir(configPath),
		Home:      home,
		Euid:      os.Geteuid(),
		Base:      os.Environ(),
	}
}

// Interactive reports whether we can draw the TUI (stdin and stderr are terminals).
func Interactive() bool {
	for _, f := range []*os.File{os.Stdin, os.Stderr} {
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
func Exec(inv core.Invocation) error {
	if inv.Script != "" {
		if _, err := os.Stat(inv.Script); err != nil {
			return fmt.Errorf("script: %w", err)
		}
	}
	bin, err := exec.LookPath(inv.Argv[0])
	if err != nil {
		return fmt.Errorf("%s: %w", inv.Argv[0], err)
	}
	err = syscall.Exec(bin, inv.Argv, inv.Env)
	if errors.Is(err, syscall.EACCES) && inv.Script != "" {
		return fmt.Errorf("%s: permission denied (chmod +x %s?)", inv.Script, inv.Script)
	}
	return fmt.Errorf("exec %s: %w", bin, err)
}
