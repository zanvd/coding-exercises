package config

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestNewPlaceholders(t *testing.T) {
	got := NewPlaceholders("a01", "clean-palindrome")
	want := Placeholders{"id": "a01", "Id": "A01", "slug": "clean-palindrome"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want, +got):\n%s", diff)
	}
}

func TestPlaceholders_Expand(t *testing.T) {
	p := NewPlaceholders("a01", "clean-palindrome")
	p["root"] = "/work"

	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "id", in: "{id}.py", want: "a01.py"},
		{name: "Id", in: "{Id}Test.php", want: "A01Test.php"},
		{name: "slug", in: "{slug}", want: "clean-palindrome"},
		{name: "every occurrence", in: "{id}/{id}_{Id}/{id}", want: "a01/a01_A01/a01"},
		{name: "run-level value given", in: "{root}/.venv/bin", want: "/work/.venv/bin"},
		{name: "run-level value not given is kept", in: "{dir}/x", want: "{dir}/x"},
		{name: "unknown is kept", in: "{nope}", want: "{nope}"},
		{name: "case matters", in: "{ID}", want: "{ID}"},
		{name: "other braces are kept", in: `a{2}{}{"a": 1}`, want: `a{2}{}{"a": 1}`},
		{name: "no placeholders", in: "pytest", want: "pytest"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := p.Expand(tt.in); got != tt.want {
				t.Errorf("expand(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
