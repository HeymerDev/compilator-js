// Package interpreter runs a compiled Costeñol program.
package interpreter

import (
	"bufio"
	"io"
	"math"
	"strings"

	"github.com/HeymerDev/compilator-js/internal/ast"
	"github.com/HeymerDev/compilator-js/internal/compiler"
	"github.com/HeymerDev/compilator-js/internal/token"
)

// Value is a runtime value: nil (declared but never assigned), float64
// (Entero and Real), string (Texto) or bool (Logico).
//
// Entero and Real share float64 to keep the original division (quirk R1)
// and number format (quirk R5). If R1 is fixed, Entero should become int64.
type Value any

// Prompt is printed before reading a value for Captura.
const Prompt = "> "

// Interpreter holds the variables and the program's input and output.
type Interpreter struct {
	vars map[string]Value
	in   *bufio.Reader
	out  *bufio.Writer
}

// New returns an interpreter that reads captures from in and prints to out.
func New(in io.Reader, out io.Writer) *Interpreter {
	return &Interpreter{
		vars: map[string]Value{},
		in:   bufio.NewReader(in),
		out:  bufio.NewWriter(out),
	}
}

// Run executes the statements in order. It only fails when writing the
// output fails.
func (it *Interpreter) Run(prog *compiler.Program) error {
	for _, stmt := range prog.Stmts {
		if err := it.exec(stmt); err != nil {
			return err
		}
	}
	return it.out.Flush()
}

func (it *Interpreter) exec(stmt ast.Stmt) error {
	switch s := stmt.(type) {
	case *ast.Declaration:
		it.vars[s.Name] = nil

	case *ast.Capture:
		it.out.WriteString(Prompt)
		// Show the prompt before waiting for the user.
		if err := it.out.Flush(); err != nil {
			return err
		}
		it.vars[s.Name] = convertInput(it.readLine(), s.Type)

	case *ast.Print:
		var b strings.Builder
		for _, arg := range s.Args {
			if arg.IsVar {
				b.WriteString(Format(it.vars[arg.Value]))
			} else {
				b.WriteString(arg.Value)
			}
		}
		b.WriteByte('\n')
		if _, err := it.out.WriteString(b.String()); err != nil {
			return err
		}

	case *ast.Assignment:
		it.vars[s.Name] = it.eval(s.Value)
	}
	return nil
}

// readLine returns the next input line without its line ending, or "" at
// the end of the input.
func (it *Interpreter) readLine() string {
	line, _ := it.in.ReadString('\n')
	line = strings.TrimSuffix(line, "\n")
	return strings.TrimSuffix(line, "\r")
}

func convertInput(text string, typ ast.Type) Value {
	switch typ {
	case ast.TypeInt:
		return parseInt(text)
	case ast.TypeReal:
		return parseFloat(text)
	case ast.TypeBool:
		return text == "verdadero"
	}
	return text
}

func (it *Interpreter) eval(e ast.Expr) Value {
	switch n := e.(type) {
	case *ast.TextLit:
		return n.Value
	case *ast.BoolLit:
		return n.Value
	case *ast.Ident:
		return it.vars[n.Name]
	}
	return it.number(e)
}

// number evaluates an arithmetic expression. The checker guarantees that it
// only contains numeric values.
func (it *Interpreter) number(e ast.Expr) float64 {
	switch n := e.(type) {
	case *ast.IntLit:
		return n.Value
	case *ast.RealLit:
		return n.Value
	case *ast.Ident:
		return toNumber(it.vars[n.Name])
	case *ast.Paren:
		return it.number(n.X)
	case *ast.Unary:
		return -it.number(n.X)
	case *ast.Binary:
		x, y := it.number(n.X), it.number(n.Y)
		switch n.Op {
		case token.Plus:
			return x + y
		case token.Minus:
			return x - y
		case token.Star:
			return x * y
		case token.Slash:
			return x / y // 1/0 is Infinity and 0/0 is NaN, as in JavaScript
		}
	}
	return math.NaN()
}

// toNumber converts like JavaScript: a variable without a value counts as 0.
func toNumber(v Value) float64 {
	switch v := v.(type) {
	case float64:
		return v
	case bool:
		if v {
			return 1
		}
		return 0
	case nil:
		return 0
	}
	return math.NaN()
}

// Format returns the text Mensaje.Texto prints for a value.
func Format(v Value) string {
	switch v := v.(type) {
	case nil:
		return "null" // quirk R4, kept
	case bool:
		if v {
			return "verdadero"
		}
		return "falso"
	case float64:
		return formatNumber(v)
	case string:
		return v
	}
	return ""
}
