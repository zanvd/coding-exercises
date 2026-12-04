package catalog

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseTask(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantMeta taskMeta
		wantBody string
		wantErr  error
	}{
		{
			name: "every key",
			src: `---
id: a01
title: Clean palindrome
unknown: abc
tier: 1
skills: [strings, two-pointers]
time: "O(n)"
space: "O(1) extra"
est_time: 1.5-2 h
---
# A1

Text
`,
			wantMeta: taskMeta{
				ID:      "a01",
				Title:   "Clean palindrome",
				Tier:    "1",
				Time:    "O(n)",
				Space:   "O(1) extra",
				EstTime: "1.5-2 h",
				Skills:  []string{"strings", "two-pointers"},
			},
			wantBody: `# A1

Text
`,
		},
		{
			name: "empty front matter",
			src: `---
---
Body
`,
			wantBody: "Body\n",
		},
		{
			// Raw strings drop carriage returns, so this case stays escaped.
			name:     "CRLF line endings",
			src:      "---\r\ntitle: T\r\n---\r\nBody\r\n",
			wantMeta: taskMeta{Title: "T"},
			wantBody: "Body\r\n",
		},
		{
			name: "horizontal rule in body",
			src: `---
title: T
---
A
---
B
`,
			wantMeta: taskMeta{Title: "T"},
			wantBody: `A
---
B
`,
		},
		{
			name: "no newline after closing delimiter",
			src: `---
title: T
---`,
			wantMeta: taskMeta{Title: "T"},
		},
		{
			name:     "no front matter",
			src:      "# A1\n",
			wantBody: "# A1\n",
			wantErr:  errNoFrontMatter,
		},
		{
			name:    "empty file",
			wantErr: errNoFrontMatter,
		},
		{
			name: "delimiter not on the first line",
			src: `
---
title: T
---
`,
			wantBody: `
---
title: T
---
`,
			wantErr: errNoFrontMatter,
		},
		{
			name: "unterminated",
			src: `---
title: T
# A1
`,
			wantBody: `---
title: T
# A1
`,
			wantErr: errUnterminatedFrontMatter,
		},
		{
			name:     "opening delimiter only",
			src:      "---",
			wantBody: "---",
			wantErr:  errUnterminatedFrontMatter,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meta, body, err := parseTask(tt.src)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("got error %v, want %v", err, tt.wantErr)
			}
			if diff := cmp.Diff(tt.wantMeta, meta); diff != "" {
				t.Errorf("metadata mismatch (-want +got):\n%s", diff)
			}
			if body != tt.wantBody {
				t.Errorf("got body %q, want %q", body, tt.wantBody)
			}
			if body := TaskBody(tt.src); body != tt.wantBody {
				t.Errorf("TaskBody: got %q, want %q", body, tt.wantBody)
			}
		})
	}
}

func TestParseTask_InvalidYAML(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{"syntax error", `---
title: [
---
Body
`},
		// The title decodes before skills fails, and must not be kept.
		{"type error", `---
title: T
skills: 5
---
Body
`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meta, body, err := parseTask(tt.src)
			if err == nil {
				t.Fatal("expected an error")
			}
			if errors.Is(err, errNoFrontMatter) || errors.Is(err, errUnterminatedFrontMatter) {
				t.Errorf("got error %v, want a decoding error", err)
			}
			if diff := cmp.Diff(taskMeta{}, meta); diff != "" {
				t.Errorf("expected zero metadata (-want +got):\n%s", diff)
			}
			if body != "Body\n" {
				t.Errorf("got body %q, want %q", body, "Body\n")
			}
		})
	}
}
