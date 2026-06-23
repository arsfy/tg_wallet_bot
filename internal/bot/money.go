package bot

import (
	"fmt"
	"math"
	"strings"
	"unicode"
)

func parseAmount(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("invalid amount")
	}
	f, err := evalAmountExpr(s)
	if err != nil {
		return 0, err
	}
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, fmt.Errorf("invalid amount")
	}
	if f < 0 {
		return 0, fmt.Errorf("amount must be positive")
	}
	cents := int64(math.Round(f * 100))
	if cents == 0 && f != 0 {
		return 0, fmt.Errorf("amount too small")
	}
	return cents, nil
}

func evalAmountExpr(input string) (float64, error) {
	input = strings.ReplaceAll(input, " ", "")
	if input == "" {
		return 0, fmt.Errorf("invalid amount")
	}
	for _, r := range input {
		if unicode.IsDigit(r) || r == '.' || r == '+' || r == '-' || r == '*' || r == '/' || r == '(' || r == ')' {
			continue
		}
		return 0, fmt.Errorf("invalid amount")
	}
	p := &exprParser{s: input}
	v, ok := p.parseExpr()
	if !ok || p.i != len(p.s) {
		return 0, fmt.Errorf("invalid amount")
	}
	return math.Round(v*100) / 100, nil
}

type exprParser struct {
	s string
	i int
}

func (p *exprParser) parseExpr() (float64, bool) {
	left, ok := p.parseTerm()
	if !ok {
		return 0, false
	}
	for p.i < len(p.s) {
		op := p.s[p.i]
		if op != '+' && op != '-' {
			break
		}
		p.i++
		right, ok := p.parseTerm()
		if !ok {
			return 0, false
		}
		if op == '+' {
			left += right
		} else {
			left -= right
		}
	}
	return left, true
}

func (p *exprParser) parseTerm() (float64, bool) {
	left, ok := p.parseFactor()
	if !ok {
		return 0, false
	}
	for p.i < len(p.s) {
		op := p.s[p.i]
		if op != '*' && op != '/' {
			break
		}
		p.i++
		right, ok := p.parseFactor()
		if !ok {
			return 0, false
		}
		if op == '*' {
			left *= right
		} else {
			if right == 0 {
				return 0, false
			}
			left /= right
		}
	}
	return left, true
}

func (p *exprParser) parseFactor() (float64, bool) {
	if p.i >= len(p.s) {
		return 0, false
	}
	if p.s[p.i] == '+' {
		p.i++
		return p.parseFactor()
	}
	if p.s[p.i] == '-' {
		p.i++
		v, ok := p.parseFactor()
		if !ok {
			return 0, false
		}
		return -v, true
	}
	if p.s[p.i] == '(' {
		p.i++
		v, ok := p.parseExpr()
		if !ok || p.i >= len(p.s) || p.s[p.i] != ')' {
			return 0, false
		}
		p.i++
		return v, true
	}
	return p.parseNumber()
}

func (p *exprParser) parseNumber() (float64, bool) {
	start := p.i
	if p.i < len(p.s) && (p.s[p.i] == '+' || p.s[p.i] == '-') {
		p.i++
	}
	dot := false
	for p.i < len(p.s) {
		c := p.s[p.i]
		if c == '.' {
			if dot {
				return 0, false
			}
			dot = true
			p.i++
			continue
		}
		if c < '0' || c > '9' {
			break
		}
		p.i++
	}
	if p.i == start || (p.i == start+1 && (p.s[start] == '+' || p.s[start] == '-')) {
		return 0, false
	}
	var f float64
	_, err := fmt.Sscanf(p.s[start:p.i], "%f", &f)
	if err != nil {
		return 0, false
	}
	return f, true
}

func formatMoney(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}