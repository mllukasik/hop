package core

import (
	"os"
	"testing"
)

// The shipped example must always be a valid config.
func TestExampleConfigIsValid(t *testing.T) {
	data, err := os.ReadFile("../../examples/config.yml")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if got := names(cfg.Commands); got != "vpn,rdp" {
		t.Errorf("top level = %s", got)
	}
	for _, s := range cfg.Commands[1].Sub {
		if s.Script == "" {
			continue
		}
		if _, err := os.Stat("../../examples/" + s.Script); err != nil {
			t.Errorf("%s: %v", s.Path(), err)
		}
	}
}
