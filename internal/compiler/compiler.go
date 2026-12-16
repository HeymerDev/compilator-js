// Package compiler runs the front end of Costeñol: lexer, parser and
// checker, line by line, collecting every diagnostic.
package compiler

import (
	"errors"
	"strings"
	"unicode"

	"github.com/HeymerDev/compilator-js/internal/ast"
	"github.com/HeymerDev/compilator-js/internal/checker"
	"github.com/HeymerDev/compilator-js/internal/diag"
	"github.com/HeymerDev/compilator-js/internal/lexer"
	"github.com/HeymerDev/compilator-js/internal/parser"
	"github.com/HeymerDev/compilator-js/internal/token"
)

// Program is a compiled program ready to run.
type Program struct {
	Stmts []ast.Stmt
}

// byteOrderMark may appear at the start of files saved by some editors.
const byteOrderMark = 0xFEFF

func isBlank(r rune) bool { return unicode.IsSpace(r) || r == byteOrderMark }

// Compile analyzes the whole source. It does not stop at the first error:
// it returns every diagnostic in line order. The program is only valid when
// there are no diagnostics.
func Compile(src string) (*Program, []diag.Diagnostic) {
	prog := &Program{}
	table := checker.NewSymbolTable()
	var diags []diag.Diagnostic

	for i, line := range strings.Split(src, "\n") {
		lineNo := i + 1
		// Trimming also removes the '\r' of Windows line endings.
		line = strings.TrimFunc(line, isBlank)
		if line == "" {
			continue
		}

		stmt, err := parseLine(lineNo, line)
		if err != nil {
			diags = append(diags, syntaxDiagnostic(lineNo, err))
			continue
		}

		diags = append(diags, checker.Check(stmt, table)...)
		prog.Stmts = append(prog.Stmts, stmt)
	}

	return prog, diags
}

func parseLine(lineNo int, line string) (ast.Stmt, error) {
	toks, err := lexer.Tokenize(lineNo, line)
	if err != nil {
		return nil, err
	}
	return parser.ParseLine(toks)
}

func syntaxDiagnostic(lineNo int, err error) diag.Diagnostic {
	var lexErr *lexer.Error
	var parseErr *parser.Error
	switch {
	case errors.As(err, &lexErr):
		return diag.SyntaxError(lexErr.Pos, lexErr.Msg)
	case errors.As(err, &parseErr):
		pos := parseErr.Pos
		pos.Line = lineNo // an empty token list has no line
		return diag.SyntaxError(pos, parseErr.Msg)
	}
	return diag.SyntaxError(token.Pos{Line: lineNo, Column: 1}, err.Error())
}
