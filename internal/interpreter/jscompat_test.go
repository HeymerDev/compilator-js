package interpreter

import (
	"math"
	"testing"
)

// sameNumber treats two NaNs as equal.
func sameNumber(a, b float64) bool {
	return a == b || (math.IsNaN(a) && math.IsNaN(b))
}

func TestParseInt(t *testing.T) {
	tests := []struct {
		in   string
		want float64
	}{
		{"17", 17},
		{"  42  ", 42},
		{"-8", -8},
		{"+3", 3},
		{"12abc", 12},
		{"12.9", 12},
		{"0x1A", 26},
		{"0X10", 16},
		{"007", 7},
		{"abc", math.NaN()},
		{"", math.NaN()},
		{"-", math.NaN()},
		{"0x", math.NaN()},
		{" \t9", 9},
	}
	for _, tt := range tests {
		if got := parseInt(tt.in); !sameNumber(got, tt.want) {
			t.Errorf("parseInt(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestParseFloat(t *testing.T) {
	tests := []struct {
		in   string
		want float64
	}{
		{"3.75", 3.75},
		{"  2.5xyz", 2.5},
		{"-0.5", -0.5},
		{".5", 0.5},
		{"5.", 5},
		{"1e3", 1000},
		{"1.5E-2", 0.015},
		{"1e", 1},
		{"Infinity", math.Inf(1)},
		{"-Infinity", math.Inf(-1)},
		{"abc", math.NaN()},
		{"", math.NaN()},
		{"+", math.NaN()},
	}
	for _, tt := range tests {
		if got := parseFloat(tt.in); !sameNumber(got, tt.want) {
			t.Errorf("parseFloat(%q) = %v, want %v", tt.in, got, tt.want)
		}
	}
}

func TestFormatNumber(t *testing.T) {
	// Go folds 0.1 + 0.2 exactly at compile time; adding at run time gives
	// the same float64 result as JavaScript.
	tenth := 0.1
	tests := []struct {
		in   float64
		want string
	}{
		{18, "18"},
		{10.0, "10"},
		{10.5, "10.5"},
		{-4, "-4"},
		{2.5, "2.5"},
		{tenth + 0.2, "0.30000000000000004"},
		{0, "0"},
		{math.Copysign(0, -1), "0"},
		{0.000001, "0.000001"},
		{0.0000015, "0.0000015"},
		{1.5e-7, "1.5e-7"},
		{1e20, "100000000000000000000"},
		{1e21, "1e+21"},
		{-2.5e25, "-2.5e+25"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{math.NaN(), "NaN"},
	}
	for _, tt := range tests {
		if got := formatNumber(tt.in); got != tt.want {
			t.Errorf("formatNumber(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
