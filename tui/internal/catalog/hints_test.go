package catalog

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseHints(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		want    []Hint
		wantErr bool
	}{
		{
			name: "sorts by level and ignores other keys",
			data: `hints:
  - level: 2
    text: |
      Store each value.
      Look up the complement.
  - level: 1
    text: Use a map.
    extra: ignored
`,
			want: []Hint{
				{Level: 1, Text: "Use a map."},
				{Level: 2, Text: `Store each value.
Look up the complement.
`},
			},
		},
		{name: "empty file"},
		{name: "no hints key", data: "other: value\n"},
		{name: "invalid YAML", data: "hints: [\n", wantErr: true},
		{
			name: "invalid level",
			data: `hints:
  - level: one
    text: Use a map.
`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseHints([]byte(tt.data))
			if (err != nil) != tt.wantErr {
				t.Fatalf("got error %v, want error: %v", err, tt.wantErr)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}
