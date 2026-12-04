package c03

import (
	"errors"
	goparser "go/parser"
	gotoken "go/token"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// intResult is an expected int result, written in decimal because it may not fit an int64.
func intResult(decimal string) Number {
	n, ok := new(big.Int).SetString(decimal, 10)
	if !ok {
		panic("bad decimal " + decimal)
	}
	return Number{Int: n}
}

func floatResult(f float64) Number { return Number{Float: f} }

func formatNumber(n Number) string {
	if n.Int != nil {
		return "int " + n.Int.String()
	}
	return "float " + strconv.FormatFloat(n.Float, 'g', -1, 64)
}

// sameNumber reports whether got equals want in value and in kind: an int is never equal
// to a float. Go's math.Pow can differ from C's pow, which Python uses, in the last bit,
// so a float result of an expression with ** may be one unit in the last place off.
func sameNumber(expr string, got, want Number) bool {
	if (got.Int == nil) != (want.Int == nil) {
		return false
	}
	if want.Int != nil {
		return got.Int.Cmp(want.Int) == 0
	}
	if got.Float == want.Float {
		return true
	}
	return strings.Contains(expr, "**") && math.Nextafter(want.Float, got.Float) == got.Float
}

// checkEvaluate checks that Evaluate(expr) gives want, which is what Python gives.
func checkEvaluate(t *testing.T, expr string, want Number) {
	t.Helper()
	got, err := Evaluate(expr)
	if err != nil || !sameNumber(expr, got, want) {
		t.Errorf("Evaluate(%q) = (%s, %v), want (%s, nil)", expr, formatNumber(got), err, formatNumber(want))
	}
}

// checkCalcError checks that err is a *CalcError.
func checkCalcError(t *testing.T, call string, err error) {
	t.Helper()
	var calcErr *CalcError
	if !errors.As(err, &calcErr) {
		t.Errorf("%s returned error %v, want a *CalcError", call, err)
	}
}

func TestTokenize(t *testing.T) {
	tests := []struct {
		expr string
		want []string
	}{
		{"3.5*(2 - -1)", []string{"3.5", "*", "(", "2", "-", "-", "1", ")"}},
		{"2**3", []string{"2", "**", "3"}},
		{"2 * * 3", []string{"2", "*", "*", "3"}},
	}
	for _, tt := range tests {
		if got, err := Tokenize(tt.expr); err != nil || !slices.Equal(got, tt.want) {
			t.Errorf("Tokenize(%q) = (%q, %v), want (%q, nil)", tt.expr, got, err, tt.want)
		}
	}
	_, err := Tokenize("2 + x")
	checkCalcError(t, `Tokenize("2 + x")`, err)
}

// TestMatchesPython checks the value and the kind: 6 / 3 is the float 2.0, but 2 * 3 is
// the int 6.
func TestMatchesPython(t *testing.T) {
	tests := []struct {
		expr string
		want Number
	}{
		{"1 + 2 * 3", intResult("7")},
		{"(1 + 2) * 3", intResult("9")},
		{"10 / 4", floatResult(2.5)},
		{"2 ** 3 ** 2", intResult("512")},
		{"-2 ** 2", intResult("-4")},
		{"(-2) ** 2", intResult("4")},
		{"2 * -3", intResult("-6")},
		{"--3", intResult("3")},
		{"1 - 2 - 3", intResult("-4")},
		{"100 / 10 / 5", floatResult(2.0)},
		{"3.5 * (2 - -1)", floatResult(10.5)},
		{"  42 ", intResult("42")},
		{"2 ** -1", floatResult(0.5)},
		{"((((7))))", intResult("7")},
		{"8 / (3 - 1) ** 2 + 0.25", floatResult(2.25)},
	}
	for _, tt := range tests {
		checkEvaluate(t, tt.expr, tt.want)
	}
}

func TestRejectsBadInput(t *testing.T) {
	for _, expr := range []string{
		"",
		"   ",
		"1 +",
		"(1 + 2",
		"1 + 2)",
		"2 * * 3",
		"1 2",
		"3..2",
		"()",
		"abc",
		"1 / 0",
		"1 / (2 - 2)",
	} {
		_, err := Evaluate(expr)
		checkCalcError(t, "Evaluate("+strconv.Quote(expr)+")", err)
	}
}

// The test file imports go/parser under another name, so the package can still have its
// own parser and token identifiers.

// forbiddenImports evaluate Go expressions for you: go/types can evaluate a constant
// expression, and os/exec could run another language's interpreter.
var forbiddenImports = []string{"go/ast", "go/constant", "go/parser", "go/token", "go/types", "os/exec"}

// checkImports fails if the Go file at path imports a forbidden package.
func checkImports(t *testing.T, path string) {
	t.Helper()
	file, err := goparser.ParseFile(gotoken.NewFileSet(), path, nil, goparser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, spec := range file.Imports {
		if name, _ := strconv.Unquote(spec.Path.Value); slices.Contains(forbiddenImports, name) {
			t.Errorf("%s imports %s; write the parser by hand", path, name)
		}
	}
}

func TestDoesNotUseGosParser(t *testing.T) {
	checkImports(t, "c03.go")
}
