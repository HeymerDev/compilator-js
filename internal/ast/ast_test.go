package ast

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/HeymerDev/compilator-js/internal/token"
)

func TestParseType(t *testing.T) {
	tests := []struct {
		in     string
		want   Type
		wantOK bool
	}{
		{"Entero", TypeInt, true},
		{"Real", TypeReal, true},
		{"Texto", TypeText, true},
		{"Logico", TypeBool, true},
		{"entero", "", false}, // keywords are case-sensitive
		{"Lógico", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		got, ok := ParseType(tt.in)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("ParseType(%q) = %q, %v; want %q, %v", tt.in, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestIsNumeric(t *testing.T) {
	for typ, want := range map[Type]bool{TypeInt: true, TypeReal: true, TypeText: false, TypeBool: false} {
		if got := typ.IsNumeric(); got != want {
			t.Errorf("%s.IsNumeric() = %v, want %v", typ, got, want)
		}
	}
}

// describe gives a short label for each node so the visiting order is easy
// to compare.
func describe(e Expr) string {
	switch n := e.(type) {
	case *IntLit:
		return fmt.Sprint(n.Value)
	case *Ident:
		return n.Name
	case *Unary:
		return "unary" + n.Op.String()
	case *Binary:
		return "binary" + n.Op.String()
	case *Paren:
		return "paren"
	}
	return fmt.Sprintf("%T", e)
}

func TestWalkVisitsInSourceOrder(t *testing.T) {
	// (a + -2) * b
	expr := &Binary{
		Op: token.Star,
		X: &Paren{X: &Binary{
			Op: token.Plus,
			X:  &Ident{Name: "a"},
			Y:  &Unary{Op: token.Minus, X: &IntLit{Value: 2}},
		}},
		Y: &Ident{Name: "b"},
	}

	var got []string
	Walk(expr, func(e Expr) { got = append(got, describe(e)) })

	want := []string{"binary'*'", "paren", "binary'+'", "a", "unary'-'", "2", "b"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Walk order = %v, want %v", got, want)
	}
}

func TestWalkNil(t *testing.T) {
	Walk(nil, func(Expr) { t.Error("fn should not be called for a nil expression") })
}
