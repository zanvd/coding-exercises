// Package c03 is C3 — Calculator: reference solution.
package c03

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode"
)

// CalcError is returned for every malformed expression and every division by zero.
type CalcError struct {
	Msg string
}

func (e *CalcError) Error() string { return e.Msg }

func calcErrorf(format string, args ...any) *CalcError {
	return &CalcError{Msg: fmt.Sprintf(format, args...)}
}

// Number is a result of Evaluate: a Python int, of any size, or a Python float.
// Exactly one is meaningful: Int when it is not nil, otherwise Float.
type Number struct {
	Int   *big.Int
	Float float64
}

func isNumberChar(r rune) bool { return '0' <= r && r <= '9' || r == '.' }

// Tokenize splits expr into number and operator tokens. It returns a *CalcError on
// bad input.
func Tokenize(expr string) ([]string, error) {
	tokens := []string{}
	runes := []rune(expr)
	for i := 0; i < len(runes); {
		r := runes[i]
		switch {
		case unicode.IsSpace(r):
			i++
		case isNumberChar(r):
			end := i
			for end < len(runes) && isNumberChar(runes[end]) {
				end++
			}
			number := string(runes[i:end])
			if number == "." || strings.Count(number, ".") > 1 {
				return nil, calcErrorf("invalid number %q", number)
			}
			tokens = append(tokens, number)
			i = end
		case r == '*' && i+1 < len(runes) && runes[i+1] == '*':
			tokens = append(tokens, "**")
			i += 2
		case strings.ContainsRune("+-*/()", r):
			tokens = append(tokens, string(r))
			i++
		default:
			return nil, calcErrorf("unexpected character %q", r)
		}
	}
	return tokens, nil
}

// toFloat converts n the way Python's float() does, failing for ints too large for a float.
func toFloat(n Number) (float64, error) {
	if n.Int == nil {
		return n.Float, nil
	}
	f, _ := new(big.Float).SetInt(n.Int).Float64()
	if math.IsInf(f, 0) {
		return 0, calcErrorf("int too large to convert to float")
	}
	return f, nil
}

func floatPow(x, y float64) (Number, error) {
	switch {
	case x == 0 && y < 0:
		return Number{}, calcErrorf("zero to a negative power")
	case x < 0 && y != math.Trunc(y):
		return Number{}, calcErrorf("complex result") // Python would return a complex number
	}
	result := math.Pow(x, y)
	if math.IsInf(result, 0) && !math.IsInf(x, 0) && !math.IsInf(y, 0) {
		return Number{}, calcErrorf("power result too large")
	}
	return Number{Float: result}, nil
}

func apply(operator string, left, right Number) (Number, error) {
	if left.Int != nil && right.Int != nil {
		a, b := left.Int, right.Int
		switch operator {
		case "+":
			return Number{Int: new(big.Int).Add(a, b)}, nil
		case "-":
			return Number{Int: new(big.Int).Sub(a, b)}, nil
		case "*":
			return Number{Int: new(big.Int).Mul(a, b)}, nil
		case "/":
			if b.Sign() == 0 {
				return Number{}, calcErrorf("division by zero")
			}
			// Python divides ints exactly and rounds once, which big.Rat does too.
			f, _ := new(big.Rat).SetFrac(a, b).Float64()
			if math.IsInf(f, 0) {
				return Number{}, calcErrorf("integer division result too large for a float")
			}
			return Number{Float: f}, nil
		case "**":
			if b.Sign() >= 0 {
				return Number{Int: new(big.Int).Exp(a, b, nil)}, nil
			}
			// A negative exponent makes Python switch to float arithmetic.
		}
	}

	a, err := toFloat(left)
	if err != nil {
		return Number{}, err
	}
	b, err := toFloat(right)
	if err != nil {
		return Number{}, err
	}
	switch operator {
	case "+":
		return Number{Float: a + b}, nil
	case "-":
		return Number{Float: a - b}, nil
	case "*":
		return Number{Float: a * b}, nil
	case "/":
		if b == 0 {
			return Number{}, calcErrorf("division by zero")
		}
		return Number{Float: a / b}, nil
	default:
		return floatPow(a, b)
	}
}

func negate(n Number) Number {
	if n.Int != nil {
		return Number{Int: new(big.Int).Neg(n.Int)}
	}
	return Number{Float: -n.Float}
}

// parser is a recursive-descent parser over Python's grammar for these operators:
//
//	expression = term {("+" | "-") term}
//	term       = unary {("*" | "/") unary}
//	unary      = ("+" | "-") unary | power
//	power      = primary ["**" unary]
//	primary    = number | "(" expression ")"
type parser struct {
	tokens   []string
	position int
}

func (p *parser) peek() string {
	if p.position < len(p.tokens) {
		return p.tokens[p.position]
	}
	return ""
}

func (p *parser) advance() string {
	token := p.peek()
	p.position++
	return token
}

func (p *parser) expression() (Number, error) {
	value, err := p.term()
	for err == nil && (p.peek() == "+" || p.peek() == "-") {
		operator := p.advance()
		var right Number
		if right, err = p.term(); err == nil {
			value, err = apply(operator, value, right)
		}
	}
	return value, err
}

func (p *parser) term() (Number, error) {
	value, err := p.unary()
	for err == nil && (p.peek() == "*" || p.peek() == "/") {
		operator := p.advance()
		var right Number
		if right, err = p.unary(); err == nil {
			value, err = apply(operator, value, right)
		}
	}
	return value, err
}

func (p *parser) unary() (Number, error) {
	switch p.peek() {
	case "+":
		p.advance()
		return p.unary()
	case "-":
		p.advance()
		value, err := p.unary()
		return negate(value), err
	}
	return p.power()
}

func (p *parser) power() (Number, error) {
	value, err := p.primary()
	if err != nil || p.peek() != "**" {
		return value, err
	}
	p.advance()
	exponent, err := p.unary()
	if err != nil {
		return Number{}, err
	}
	return apply("**", value, exponent)
}

func (p *parser) primary() (Number, error) {
	token := p.advance()
	switch token {
	case "":
		return Number{}, calcErrorf("unexpected end of expression")
	case "(":
		value, err := p.expression()
		if err != nil {
			return Number{}, err
		}
		if p.advance() != ")" {
			return Number{}, calcErrorf("missing closing parenthesis")
		}
		return value, nil
	case "+", "-", "*", "/", "**", ")":
		return Number{}, calcErrorf("unexpected operator %q", token)
	}
	if strings.Contains(token, ".") {
		// Like Python's float(), a literal too large for a float becomes infinity.
		f, err := strconv.ParseFloat(token, 64)
		if err != nil && !math.IsInf(f, 0) {
			return Number{}, calcErrorf("invalid number %q", token)
		}
		return Number{Float: f}, nil
	}
	n, ok := new(big.Int).SetString(token, 10)
	if !ok {
		return Number{}, calcErrorf("invalid number %q", token)
	}
	return Number{Int: n}, nil
}

// Evaluate evaluates expr with Python's arithmetic semantics. It returns a *CalcError on
// errors.
func Evaluate(expr string) (Number, error) {
	tokens, err := Tokenize(expr)
	if err != nil {
		return Number{}, err
	}
	if len(tokens) == 0 {
		return Number{}, calcErrorf("empty expression")
	}
	p := &parser{tokens: tokens}
	value, err := p.expression()
	if err != nil {
		return Number{}, err
	}
	if token := p.peek(); token != "" {
		return Number{}, calcErrorf("unexpected token %q", token)
	}
	return value, nil
}
