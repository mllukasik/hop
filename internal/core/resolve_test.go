package core

import (
	"errors"
	"reflect"
	"testing"
)

func ptr(s string) *string { return &s }

func leafWithParams() *Node {
	return &Node{Name: "x", Run: "true", Params: []Param{
		{Name: "host", Type: TypeChoice, Options: []string{"a", "b"}},
		{Name: "user", Type: TypeText, Default: ptr("jan")},
		{Name: "password", Type: TypeSecret},
		{Name: "token", Type: TypeSecret, Default: ptr("t0k3n")},
	}}
}

func TestResolveUsesFlagsThenDefaults(t *testing.T) {
	r := Resolve(leafWithParams(), map[string]string{"host": "b"})

	want := map[string]string{"host": "b", "user": "jan", "token": "t0k3n"}
	if !reflect.DeepEqual(r.Values, want) {
		t.Errorf("Values = %v, want %v", r.Values, want)
	}
	if got := r.MissingNames(); !reflect.DeepEqual(got, []string{"password"}) {
		t.Errorf("Missing = %v, want [password]", got)
	}
}

func TestResolveFlagBeatsDefault(t *testing.T) {
	r := Resolve(leafWithParams(), map[string]string{"user": "ola"})
	if r.Values["user"] != "ola" {
		t.Errorf("user = %q, want ola", r.Values["user"])
	}
}

func TestResolveMissingKeepsConfigOrder(t *testing.T) {
	r := Resolve(leafWithParams(), nil)
	if got := r.MissingNames(); !reflect.DeepEqual(got, []string{"host", "password"}) {
		t.Errorf("Missing = %v", got)
	}
	if r.Missing[0].Type != TypeChoice {
		t.Error("Missing should carry the whole param, not just the name")
	}
}

func TestDefaultsNote(t *testing.T) {
	cases := []struct {
		given map[string]string
		want  string
	}{
		{nil, "using defaults: user=jan token=****"},
		{map[string]string{"user": "ola"}, "using defaults: token=****"},
		{map[string]string{"user": "ola", "token": "x"}, ""},
	}
	for _, tc := range cases {
		if got := Resolve(leafWithParams(), tc.given).DefaultsNote(); got != tc.want {
			t.Errorf("given %v: note = %q, want %q", tc.given, got, tc.want)
		}
	}
}

func TestCompleteMergesAnswers(t *testing.T) {
	r := Resolve(leafWithParams(), nil)
	values, err := r.Complete(map[string]string{"host": "a", "password": "p"})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"host": "a", "user": "jan", "password": "p", "token": "t0k3n"}
	if !reflect.DeepEqual(values, want) {
		t.Errorf("values = %v, want %v", values, want)
	}
	if _, ok := r.Values["password"]; ok {
		t.Error("Complete must not modify the Resolution")
	}
}

func TestCompleteReportsMissing(t *testing.T) {
	r := Resolve(leafWithParams(), nil)
	_, err := r.Complete(map[string]string{"host": "a"})

	var miss MissingError
	if !errors.As(err, &miss) {
		t.Fatalf("err = %v, want MissingError", err)
	}
	if err.Error() != "missing --password" {
		t.Errorf("err = %q", err.Error())
	}
}

func TestMissingErrorMessage(t *testing.T) {
	if got := (MissingError{"host", "user"}).Error(); got != "missing --host, --user" {
		t.Errorf("got %q", got)
	}
}
