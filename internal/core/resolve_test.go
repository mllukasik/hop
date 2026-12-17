package core

import (
	"errors"
	"reflect"
	"testing"
)

func ptr(s string) *string { return &s }

func leaf() *Node {
	return &Node{Name: "x", Run: "true", Params: []Param{
		{Name: "host", Type: TypeChoice, Options: []string{"a", "b"}},
		{Name: "user", Type: TypeText, Default: ptr("jan")},
		{Name: "password", Type: TypeSecret},
		{Name: "token", Type: TypeSecret, Default: ptr("t0k3n")},
	}}
}

func TestResolve(t *testing.T) {
	r := Resolve(leaf(), map[string]string{"host": "b"})

	wantValues := map[string]string{"host": "b", "user": "jan", "token": "t0k3n"}
	if !reflect.DeepEqual(r.Values, wantValues) {
		t.Errorf("values = %v", r.Values)
	}
	if got := r.MissingNames(); !reflect.DeepEqual(got, []string{"password"}) {
		t.Errorf("missing = %v", got)
	}
	if got := r.DefaultsNote(); got != "using defaults: user=jan token=****" {
		t.Errorf("note = %q", got)
	}
}

func TestResolveFlagBeatsDefault(t *testing.T) {
	r := Resolve(leaf(), map[string]string{"user": "ola"})
	if r.Values["user"] != "ola" {
		t.Errorf("user = %q", r.Values["user"])
	}
	if got := r.DefaultsNote(); got != "using defaults: token=****" {
		t.Errorf("flags must not show up as defaults: %q", got)
	}
}

func TestComplete(t *testing.T) {
	r := Resolve(leaf(), nil)

	_, err := r.Complete(map[string]string{"host": "a"})
	var miss MissingError
	if !errors.As(err, &miss) || err.Error() != "missing --password" {
		t.Fatalf("err = %v", err)
	}

	values, err := r.Complete(map[string]string{"host": "a", "password": "p"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"host": "a", "user": "jan", "password": "p", "token": "t0k3n"}
	if !reflect.DeepEqual(values, want) {
		t.Errorf("values = %v", values)
	}
}
