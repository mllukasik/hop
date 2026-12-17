package core

import (
	"strings"
	"testing"
)

func TestValidateAcceptsSample(t *testing.T) {
	cfg := mustParse(t, sample)
	if err := Validate(cfg); err != nil {
		t.Fatal(err)
	}
}

func TestValidateDefaultsTypeToText(t *testing.T) {
	cfg := mustParse(t, sample)
	if p := cfg.Commands[0].Sub[0].Params[0]; p.Type != TypeText {
		t.Errorf("param without type = %q, want %q", p.Type, TypeText)
	}
}

func TestValidateRejects(t *testing.T) {
	cases := []struct{ yml, want string }{
		{`commands: {}`, "no commands"},
		{"x: 1", "unknown key"},
		{`commands: {a: {description: x}}`, "needs exactly one of run, script or sub"},
		{`commands: {a: {run: x, script: y}}`, "needs exactly one of run, script or sub"},
		{`commands: {a: {run: x, sub: {b: {run: y}}}}`, "needs exactly one of run, script or sub"},
		{`commands: {a: {root: true, sub: {b: {run: y}}}}`, "leaf commands"},
		{`commands: {a: {sub: {b: {run: y}}, params: [{name: e}]}}`, "leaf commands"},
		{`commands: {"a b": {run: x}}`, "invalid name"},
		{`commands: {a: {sub: {b: {description: nested broken}}}}`, `"a/b"`},
		{`commands: {a: {run: x, params: [{type: text}]}}`, "invalid name"},
		{`commands: {a: {run: x, params: [{name: e}, {name: e}]}}`, "duplicate param"},
		{`commands: {a: {run: x, params: [{name: quiet}]}}`, "reserved"},
		{`commands: {a: {run: x, params: [{name: help}]}}`, "reserved"},
		{`commands: {a: {run: x, params: [{name: e, type: nope}]}}`, `unknown type "nope"`},
		{`commands: {a: {run: x, params: [{name: e, type: choice}]}}`, "needs options"},
		{`commands: {a: {run: x, params: [{name: e, options: [x]}]}}`, "only allowed for type choice"},
		{`commands: {a: {run: x, params: [{name: e, type: choice, options: [x], default: y}]}}`, "not one of the options"},
	}
	for _, tc := range cases {
		_, err := Parse([]byte(tc.yml))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s\n  err = %v, want it to contain %q", tc.yml, err, tc.want)
		}
	}
}

func TestValidateErrorHasLine(t *testing.T) {
	yml := "commands:\n  a:\n    run: x\n  b:\n    description: nothing to run\n"
	_, err := Parse([]byte(yml))
	if err == nil || !strings.Contains(err.Error(), "line 4:") {
		t.Errorf("err = %v, want line 4", err)
	}
}
