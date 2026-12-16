package interpreter

// This file reproduces how the original JavaScript CLI converted and printed
// numbers, so programs keep their output. It is isolated here so that
// changing quirks R5 (number format) and R7 (invalid captured numbers) only
// touches this file.

import (
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const byteOrderMark = 0xFEFF

func trimLeadingSpace(s string) string {
	return strings.TrimLeftFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == byteOrderMark })
}

// parseInt behaves like JavaScript's parseInt without a radix: it reads the
// longest numeric prefix ("12abc" → 12, "0x1A" → 26) and returns NaN when
// there are no digits (quirk R7).
func parseInt(s string) float64 {
	s = trimLeadingSpace(s)

	sign := 1.0
	if s != "" && (s[0] == '+' || s[0] == '-') {
		if s[0] == '-' {
			sign = -1
		}
		s = s[1:]
	}

	base := 10
	if len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		base = 16
		s = s[2:]
	}

	result, digits := 0.0, 0
	for _, r := range s {
		d := digitValue(r)
		if d < 0 || d >= base {
			break
		}
		result = result*float64(base) + float64(d)
		digits++
	}

	if digits == 0 {
		return math.NaN()
	}
	return sign * result
}

func digitValue(r rune) int {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0')
	case r >= 'a' && r <= 'z':
		return int(r-'a') + 10
	case r >= 'A' && r <= 'Z':
		return int(r-'A') + 10
	}
	return -1
}

var floatPrefix = regexp.MustCompile(`^[+-]?(Infinity|(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?)`)

// parseFloat behaves like JavaScript's parseFloat: it reads the longest
// numeric prefix ("3.75abc" → 3.75) and returns NaN when there is none.
func parseFloat(s string) float64 {
	prefix := floatPrefix.FindString(trimLeadingSpace(s))
	switch strings.TrimLeft(prefix, "+-") {
	case "":
		return math.NaN()
	case "Infinity":
		if strings.HasPrefix(prefix, "-") {
			return math.Inf(-1)
		}
		return math.Inf(1)
	}
	n, err := strconv.ParseFloat(prefix, 64)
	if err != nil {
		return math.NaN()
	}
	return n
}

// formatNumber prints a number the way JavaScript does (quirk R5):
// 10.0 → "10", 0.1+0.2 → "0.30000000000000004", 1/0 → "Infinity",
// 1e21 → "1e+21", 1.5e-7 → "1.5e-7".
func formatNumber(n float64) string {
	switch {
	case math.IsNaN(n):
		return "NaN"
	case math.IsInf(n, 1):
		return "Infinity"
	case math.IsInf(n, -1):
		return "-Infinity"
	case n == 0:
		return "0" // also -0
	}

	if abs := math.Abs(n); abs >= 1e-6 && abs < 1e21 {
		return strconv.FormatFloat(n, 'f', -1, 64)
	}

	// Go writes "1.5e-07"; JavaScript writes "1.5e-7".
	mantissa, exp, _ := strings.Cut(strconv.FormatFloat(n, 'e', -1, 64), "e")
	sign, digits := exp[:1], strings.TrimLeft(exp[1:], "0")
	if digits == "" {
		digits = "0"
	}
	return mantissa + "e" + sign + digits
}
