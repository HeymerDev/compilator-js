// Package diag defines the diagnostics (compile errors) reported to the user.
//
// The text printed to the user is in Spanish, because it is part of the
// Costeñol language. Positions keep the column so it can be shown in the
// future; today only the line is printed.
package diag

import (
	"fmt"

	"github.com/HeymerDev/compilator-js/internal/token"
)

// Kind classifies a diagnostic.
type Kind int

const (
	// Syntax is a lexical or syntax error. Its Message is an internal detail
	// (in English) that is not printed.
	Syntax Kind = iota
	// Semantic is a type or variable error. Its Message is printed as is.
	Semantic
)

// Diagnostic is one error found while compiling.
type Diagnostic struct {
	Kind    Kind
	Pos     token.Pos
	Message string
}

// String returns the text printed to the user.
func (d Diagnostic) String() string {
	if d.Kind == Syntax {
		return fmt.Sprintf("Error sintáctico en línea %d", d.Pos.Line)
	}
	return fmt.Sprintf("Error en línea %d: %s", d.Pos.Line, d.Message)
}

// Errorf builds a semantic diagnostic.
func Errorf(pos token.Pos, format string, args ...any) Diagnostic {
	return Diagnostic{Kind: Semantic, Pos: pos, Message: fmt.Sprintf(format, args...)}
}

// SyntaxError builds a syntax diagnostic with an internal detail message.
func SyntaxError(pos token.Pos, detail string) Diagnostic {
	return Diagnostic{Kind: Syntax, Pos: pos, Message: detail}
}
