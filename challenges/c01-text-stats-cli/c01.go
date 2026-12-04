// Command c01 is C1 — Text stats CLI.
//
// Tokenize text and report word statistics. The package is a command, so it builds and
// runs with `go run . notes.txt` as well as being driven by the tests through Run.
package main

import (
	"io"
	"os"
)

// Stats holds the statistics Analyze returns. The JSON tags give the keys of --json.
type Stats struct {
	Lines         int         `json:"lines"`
	Words         int         `json:"words"`
	Unique        int         `json:"unique"`
	AvgWordLength float64     `json:"avg_word_length"`
	Top           []WordCount `json:"top"`
}

// WordCount is one entry of Stats.Top. In the --json output it is the two-element array
// ["word", count], not an object.
type WordCount struct {
	Word  string
	Count int
}

// Tokenize lowercases the text and returns words made of letters, digits and apostrophes.
func Tokenize(text string) []string {
	panic("implement Tokenize")
}

// Analyze returns line, word, uniqueness and top-word statistics for text.
func Analyze(text string, top int) Stats {
	panic("implement Analyze")
}

// Run runs the CLI with args (without the program name) and returns its exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	panic("implement Run")
}

func main() {
	os.Exit(Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
