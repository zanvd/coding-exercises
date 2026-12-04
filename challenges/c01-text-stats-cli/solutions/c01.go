// Command c01 is C1 — Text stats CLI: reference solution.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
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

// MarshalJSON encodes the pair as ["word", count], like a Python tuple.
func (wc WordCount) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{wc.Word, wc.Count})
}

func isWordByte(b byte) bool {
	return 'a' <= b && b <= 'z' || '0' <= b && b <= '9' || b == '\''
}

// Tokenize lowercases the text and returns words made of letters, digits and apostrophes.
func Tokenize(text string) []string {
	words := []string{}
	for _, word := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return r >= 0x80 || !isWordByte(byte(r))
	}) {
		if word = strings.Trim(word, "'"); word != "" {
			words = append(words, word)
		}
	}
	return words
}

// countLines counts lines the way Python's str.splitlines does.
func countLines(text string) int {
	lines := 0
	atLineStart := true
	for i, r := range text {
		switch r {
		case '\r':
			if strings.HasPrefix(text[i+1:], "\n") {
				continue // the \n ends this line
			}
			fallthrough
		case '\n', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
			lines++
			atLineStart = true
		default:
			atLineStart = false
		}
	}
	if !atLineStart {
		lines++
	}
	return lines
}

// Analyze returns line, word, uniqueness and top-word statistics for text.
func Analyze(text string, top int) Stats {
	words := Tokenize(text)
	counts := map[string]int{}
	letters := 0
	for _, word := range words {
		counts[word]++
		letters += len(word)
	}

	average := 0.0
	if len(words) > 0 {
		// Formatting to two decimals rounds the exact value, as Python's round does.
		average, _ = strconv.ParseFloat(strconv.FormatFloat(float64(letters)/float64(len(words)), 'f', 2, 64), 64)
	}

	ranked := make([]WordCount, 0, len(counts))
	for _, word := range slices.Sorted(maps.Keys(counts)) {
		ranked = append(ranked, WordCount{word, counts[word]})
	}
	slices.SortStableFunc(ranked, func(a, b WordCount) int { return cmp.Compare(b.Count, a.Count) })

	return Stats{
		Lines:         countLines(text),
		Words:         len(words),
		Unique:        len(counts),
		AvgWordLength: average,
		Top:           ranked[:min(max(top, 0), len(ranked))],
	}
}

// parseArgs parses PATH [--top N] [--json], with the flags before or after the path.
func parseArgs(args []string, stderr io.Writer) (path string, top int, asJSON bool, err error) {
	flags := flag.NewFlagSet("textstats", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.IntVar(&top, "top", 5, "number of top words")
	flags.BoolVar(&asJSON, "json", false, "print the stats as JSON")
	flags.Usage = func() { fmt.Fprintln(stderr, "usage: textstats PATH [--top N] [--json]") }

	// The flag package stops at the first positional argument, so parse again after it.
	var positional []string
	for {
		if err := flags.Parse(args); err != nil {
			return "", 0, false, err
		}
		if flags.NArg() == 0 {
			break
		}
		positional = append(positional, flags.Arg(0))
		args = flags.Args()[1:]
	}
	if len(positional) != 1 {
		flags.Usage()
		return "", 0, false, errors.New("expected exactly one PATH")
	}
	return positional[0], top, asJSON, nil
}

// formatFloat prints a float the way Python's str does for these values: 3.11, 2.0, 0.0.
func formatFloat(f float64) string {
	s := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

// Run runs the CLI with args (without the program name) and returns its exit code.
func Run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	path, top, asJSON, err := parseArgs(args, stderr)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		return 2
	}

	var data []byte
	if path == "-" {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(path)
	}
	if errors.Is(err, fs.ErrNotExist) {
		fmt.Fprintf(stderr, "error: %s not found\n", path)
		return 1
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	result := Analyze(string(data), top)
	if asJSON {
		encoded, err := json.Marshal(result)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "%s\n", encoded)
		return 0
	}

	fmt.Fprintf(stdout, "lines: %d\n", result.Lines)
	fmt.Fprintf(stdout, "words: %d\n", result.Words)
	fmt.Fprintf(stdout, "unique: %d\n", result.Unique)
	fmt.Fprintf(stdout, "avg_word_length: %s\n", formatFloat(result.AvgWordLength))
	fmt.Fprintln(stdout, "top:")
	for _, wc := range result.Top {
		fmt.Fprintf(stdout, "  %s: %d\n", wc.Word, wc.Count)
	}
	return 0
}

func main() {
	os.Exit(Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
