// Package c03 is C3 — Calculator.
//
// Tokenize arithmetic expressions and evaluate them with Python's semantics, by hand: the
// tests reject importing Go's own parser and constant evaluator (go/parser, go/types,
// go/constant and the like).
package c03

import "math/big"

// CalcError is returned for every malformed expression and every division by zero.
type CalcError struct {
	Msg string
}

func (e *CalcError) Error() string { return e.Msg }

// Number is a result of Evaluate: a Python int, of any size, or a Python float.
// Exactly one is meaningful: Int when it is not nil, otherwise Float.
type Number struct {
	Int   *big.Int
	Float float64
}

// Tokenize splits expr into number and operator tokens. It returns a *CalcError on
// bad input.
func Tokenize(expr string) ([]string, error) {
	panic("implement Tokenize")
}

// Evaluate evaluates expr with Python's arithmetic semantics. It returns a *CalcError on
// errors.
func Evaluate(expr string) (Number, error) {
	panic("implement Evaluate")
}
