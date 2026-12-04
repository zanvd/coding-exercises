package catalog

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestFilterExplanation(t *testing.T) {
	langs := []string{"Python", "Go", "PHP", "TypeScript"}

	tests := []struct {
		name     string
		selected string
		md       string
		want     string
	}{
		{
			name:     "H3 language headings under a shared parent",
			selected: "Go",
			md: `# A1

## Approach
Two pointers.

## Language notes
### Python
Use str.isalnum.

### Go
Use unicode.IsLetter.

### PHP
Use ctype_alnum.
`,
			want: `# A1

## Approach
Two pointers.

## Language notes
### Go
Use unicode.IsLetter.

`,
		},
		{
			name:     "H2 language headings",
			selected: "Python",
			md: `Intro text.

## Python
py

## Go
go

## Complexity
O(n)
`,
			want: `Intro text.

## Python
py

## Complexity
O(n)
`,
		},
		{
			name:     "a language section runs to the next heading of the same or a higher level",
			selected: "Go",
			md: `## Language notes
### Python
py
#### Details
py details

### Go
go
#### Details
go details

## Complexity
O(n)
`,
			want: `## Language notes
### Go
go
#### Details
go details

## Complexity
O(n)
`,
		},
		{
			name:     "heading names match case-insensitively",
			selected: "TypeScript",
			md:       "## typescript\nts\n\n## PYTHON\npy\n",
			want:     "## typescript\nts\n\n",
		},
		{
			name:     "heading with a closing sequence",
			selected: "Go",
			md:       "## Python ##\npy\n\n## Go ##\ngo\n",
			want:     "## Go ##\ngo\n",
		},
		{
			name:     "hash lines inside a backtick fence are not headings",
			selected: "Python",
			md: "## Python\n" +
				"```python\n" +
				"# Go\n" +
				"## Go\n" +
				"```\n" +
				"after\n" +
				"\n" +
				"## Go\n" +
				"go\n",
			want: "## Python\n" +
				"```python\n" +
				"# Go\n" +
				"## Go\n" +
				"```\n" +
				"after\n" +
				"\n",
		},
		{
			name:     "hash lines inside a tilde fence are not headings",
			selected: "Python",
			md: "## Python\n" +
				"~~~sh\n" +
				"## Go\n" +
				"~~~\n" +
				"\n" +
				"## Go\n" +
				"go\n",
			want: "## Python\n" +
				"~~~sh\n" +
				"## Go\n" +
				"~~~\n" +
				"\n",
		},
		{
			name:     "a fence closes only with the same character and at least the same length",
			selected: "Python",
			md: "## Python\n" +
				"````\n" +
				"```\n" +
				"~~~~\n" +
				"## Go\n" +
				"````\n" +
				"\n" +
				"## Go\n" +
				"go\n",
			want: "## Python\n" +
				"````\n" +
				"```\n" +
				"~~~~\n" +
				"## Go\n" +
				"````\n" +
				"\n",
		},
		{
			name:     "a heading after a closed fence is recognized again",
			selected: "Python",
			md:       "## Python\n```\ncode\n```\n## Go\ngo\n",
			want:     "## Python\n```\ncode\n```\n",
		},
		{
			name:     "hash lines without a space are not headings",
			selected: "Python",
			md:       "## Python\n#Go\n#!/bin/sh\n\n## Go\ngo\n",
			want:     "## Python\n#Go\n#!/bin/sh\n\n",
		},
		{
			name:     "indented code is not a heading",
			selected: "Python",
			md:       "## Python\n\n    ## Go\n\n## Go\ngo\n",
			want:     "## Python\n\n    ## Go\n\n",
		},
		{
			name:     "emptied parent section is dropped",
			selected: "Go",
			md: `# A1

## Approach
Two pointers.

## Language notes
### Python
py
`,
			want: `# A1

## Approach
Two pointers.

`,
		},
		{
			name:     "a parent emptied through an emptied child is dropped too",
			selected: "Go",
			md: `## Approach
text

## Notes
### More
#### Python
py
`,
			want: `## Approach
text

`,
		},
		{
			name:     "a parent that keeps its own text stays",
			selected: "Go",
			md: `## Language notes
Differences below.
### Python
py
`,
			want: `## Language notes
Differences below.
`,
		},
		{
			name:     "shared sections and the preamble are kept",
			selected: "Go",
			md: `Preamble.

# A1

## Approach
Shared.

### Why it works
Also shared.

## Go
go

## Python
py
`,
			want: `Preamble.

# A1

## Approach
Shared.

### Why it works
Also shared.

## Go
go

`,
		},
		{
			name:     "the selected language's section is kept even when empty",
			selected: "Go",
			md:       "## Go\n## Python\npy\n",
			want:     "## Go\n",
		},
		{
			name:     "a language that isn't configured is shared text",
			selected: "Go",
			md:       "## Go\ngo\n\n## Rust\nrust\n",
			want:     "## Go\ngo\n\n## Rust\nrust\n",
		},
		{
			name:     "a level 1 heading is never a language heading",
			selected: "Go",
			md:       "# Python\nshared\n\n## Go\ngo\n",
			want:     "# Python\nshared\n\n## Go\ngo\n",
		},
		{
			name:     "no language headings leaves the file unchanged",
			selected: "Go",
			md:       "# A1\n\n## Approach\n\n## Complexity\nO(n)\n\n```\n## Python\n```\n",
			want:     "# A1\n\n## Approach\n\n## Complexity\nO(n)\n\n```\n## Python\n```\n",
		},
		{
			name:     "empty file",
			selected: "Go",
			md:       "",
			want:     "",
		},
		{
			name:     "CRLF line endings are kept",
			selected: "Go",
			md:       "## Python\r\npy\r\n\r\n## Go\r\ngo\r\n",
			want:     "## Go\r\ngo\r\n",
		},
		{
			name:     "no trailing newline",
			selected: "Go",
			md:       "## Python\npy\n## Go\ngo",
			want:     "## Go\ngo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FilterExplanation(tt.md, tt.selected, langs)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("mismatch (-want, +got):\n%s", diff)
			}
		})
	}
}
