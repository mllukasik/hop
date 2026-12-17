// Package runner replaces the hop process with the configured command.
package runner

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/mllukasik/hop/internal/config"
)

// Exec runs the leaf command n with the given param values passed as
// HOP_<NAME> environment variables. On success it never returns: the
// process is replaced via execve, so the command owns the terminal and its
// exit code goes straight back to the shell.
func Exec(cfg *config.Config, n *config.Node, values map[string]string) error {
	argv, err := commandArgv(cfg, n)
	if err != nil {
		return err
	}

	env := os.Environ()
	var names []string
	for _, p := range n.Params {
		env = append(env, p.EnvName()+"="+values[p.Name])
		names = append(names, p.EnvName())
	}

	if n.Root && os.Geteuid() != 0 {
		// sudo drops the environment by default, so keep exactly our params.
		pre := []string{"sudo"}
		if len(names) > 0 {
			pre = append(pre, "--preserve-env="+strings.Join(names, ","))
		}
		argv = append(append(pre, "--"), argv...)
	}

	bin, err := exec.LookPath(argv[0])
	if err != nil {
		return fmt.Errorf("%s: %w", argv[0], err)
	}
	err = syscall.Exec(bin, argv, env)
	if errors.Is(err, syscall.EACCES) && n.Script != "" {
		return fmt.Errorf("%s: permission denied (chmod +x %s?)", argv[len(argv)-1], argv[len(argv)-1])
	}
	return fmt.Errorf("exec %s: %w", bin, err)
}

func commandArgv(cfg *config.Config, n *config.Node) ([]string, error) {
	if n.Run != "" {
		return []string{"/bin/sh", "-c", n.Run}, nil
	}
	path := n.Script
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		path = filepath.Join(home, path[2:])
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(cfg.Dir, path)
	}
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("script for %s: %w", n.Path(), err)
	}
	return []string{path}, nil
}
