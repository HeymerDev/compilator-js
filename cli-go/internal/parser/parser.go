// Package parser construye una sentencia del AST a partir de los tokens de
// una línea.
//
// Gramática (una sentencia por línea):
//
//	sentencia   = declaracion | captura | mensaje | asignacion
//	declaracion = IDENT TIPO ";"
//	captura     = IDENT "=" "Captura" "." TIPO "(" ")" ";"
//	mensaje     = "Mensaje" "." "Texto" "(" argumento { "," argumento } ")" ";"
//	argumento   = TEXTO | IDENT
//	asignacion  = IDENT "=" expresion ";"
//	expresion   = termino { ("+" | "-") termino }
//	termino     = factor { ("*" | "/") factor }
//	factor      = "-" factor | primario
//	primario    = ENTERO | REAL | TEXTO | IDENT | "(" expresion ")"
package parser

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/HeymerDev/compilator-js/cli-go/internal/ast"
	"github.com/HeymerDev/compilator-js/cli-go/internal/lexer"
)

// Error es un error sintáctico.
type Error struct {
	Columna int
	Mensaje string
}

func (e *Error) Error() string { return fmt.Sprintf("columna %d: %s", e.Columna, e.Mensaje) }

type parser struct {
	tokens []lexer.Token
	pos    int
}

// AnalizarLinea convierte los tokens de una línea en una sentencia.
func AnalizarLinea(tokens []lexer.Token) (ast.Sentencia, error) {
	p := &parser{tokens: tokens}
	return p.sentencia()
}

func (p *parser) actual() (lexer.Token, bool) {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos], true
	}
	return lexer.Token{}, false
}

func (p *parser) mirar(desplazamiento int) (lexer.Token, bool) {
	i := p.pos + desplazamiento
	if i < len(p.tokens) {
		return p.tokens[i], true
	}
	return lexer.Token{}, false
}

func (p *parser) error(mensaje string) error {
	columna := 0
	if t, ok := p.actual(); ok {
		columna = t.Columna
	} else if len(p.tokens) > 0 {
		ultimo := p.tokens[len(p.tokens)-1]
		columna = ultimo.Columna + len([]rune(ultimo.Texto))
	}
	return &Error{columna, mensaje}
}

func (p *parser) esperar(tipo lexer.Tipo) (lexer.Token, error) {
	t, ok := p.actual()
	if !ok || t.Tipo != tipo {
		return lexer.Token{}, p.error(fmt.Sprintf("se esperaba %s", tipo))
	}
	p.pos++
	return t, nil
}

func (p *parser) esperarPalabra(palabra string) error {
	t, ok := p.actual()
	if !ok || t.Tipo != lexer.Identificador || t.Texto != palabra {
		return p.error(fmt.Sprintf("se esperaba '%s'", palabra))
	}
	p.pos++
	return nil
}

func (p *parser) esperarTipo() (ast.TipoDato, error) {
	t, ok := p.actual()
	if ok && t.Tipo == lexer.Identificador {
		if tipo, valido := ast.TipoDesdeTexto(t.Texto); valido {
			p.pos++
			return tipo, nil
		}
	}
	return "", p.error("se esperaba un tipo (Entero, Real, Texto o Logico)")
}

// fin exige ";" y que no quede nada más en la línea.
func (p *parser) fin() error {
	if _, err := p.esperar(lexer.PuntoYComa); err != nil {
		return err
	}
	if _, sobra := p.actual(); sobra {
		return p.error("sobra texto después de ';'")
	}
	return nil
}

// Fuera de una declaración o de Mensaje.Texto, un nombre no puede empezar con
// ñ (rareza R2 de la especificación, se mantiene).
func empiezaConEnie(nombre string) bool {
	return strings.HasPrefix(nombre, "ñ") || strings.HasPrefix(nombre, "Ñ")
}

func (p *parser) sentencia() (ast.Sentencia, error) {
	primero, ok := p.actual()
	if !ok || primero.Tipo != lexer.Identificador {
		return nil, p.error("se esperaba una instrucción")
	}
	segundo, haySegundo := p.mirar(1)
	if !haySegundo {
		return nil, &Error{primero.Columna, "instrucción incompleta"}
	}

	switch {
	case primero.Texto == "Mensaje" && segundo.Tipo == lexer.Punto:
		return p.mensaje()
	case segundo.Tipo == lexer.Identificador:
		return p.declaracion()
	case segundo.Tipo == lexer.Igual:
		if empiezaConEnie(primero.Texto) {
			return nil, p.error("nombre de variable no válido")
		}
		if tercero, _ := p.mirar(2); tercero.Tipo == lexer.Identificador && tercero.Texto == "Captura" {
			return p.captura()
		}
		return p.asignacion()
	}
	return nil, p.error("instrucción no reconocida")
}

func (p *parser) declaracion() (ast.Sentencia, error) {
	nombre, _ := p.esperar(lexer.Identificador)
	tipo, err := p.esperarTipo()
	if err != nil {
		return nil, err
	}
	if err := p.fin(); err != nil {
		return nil, err
	}
	return ast.Declaracion{Nombre: nombre.Texto, Tipo: tipo}, nil
}

func (p *parser) captura() (ast.Sentencia, error) {
	nombre, _ := p.esperar(lexer.Identificador)
	p.pos += 2 // "=" y "Captura"
	if _, err := p.esperar(lexer.Punto); err != nil {
		return nil, err
	}
	tipo, err := p.esperarTipo()
	if err != nil {
		return nil, err
	}
	if _, err := p.esperar(lexer.ParenIzq); err != nil {
		return nil, err
	}
	if _, err := p.esperar(lexer.ParenDer); err != nil {
		return nil, err
	}
	if err := p.fin(); err != nil {
		return nil, err
	}
	return ast.Captura{Nombre: nombre.Texto, Tipo: tipo}, nil
}

func (p *parser) mensaje() (ast.Sentencia, error) {
	p.pos += 2 // "Mensaje" y "."
	if err := p.esperarPalabra("Texto"); err != nil {
		return nil, err
	}
	if _, err := p.esperar(lexer.ParenIzq); err != nil {
		return nil, err
	}

	var argumentos []ast.Argumento
	for {
		t, ok := p.actual()
		if !ok {
			return nil, p.error("se esperaba un texto o una variable")
		}
		switch t.Tipo {
		case lexer.LitTexto:
			argumentos = append(argumentos, ast.Argumento{Valor: t.Texto})
		case lexer.Identificador:
			argumentos = append(argumentos, ast.Argumento{Valor: t.Texto, EsVariable: true})
		default:
			return nil, p.error("se esperaba un texto o una variable")
		}
		p.pos++

		if siguiente, ok := p.actual(); ok && siguiente.Tipo == lexer.Coma {
			p.pos++
			continue
		}
		break
	}

	if _, err := p.esperar(lexer.ParenDer); err != nil {
		return nil, err
	}
	if err := p.fin(); err != nil {
		return nil, err
	}
	return ast.Mensaje{Argumentos: argumentos}, nil
}

func (p *parser) asignacion() (ast.Sentencia, error) {
	nombre, _ := p.esperar(lexer.Identificador)
	p.pos++ // "="

	valor, err := p.expresion()
	if err != nil {
		return nil, err
	}
	if err := p.fin(); err != nil {
		return nil, err
	}

	// `x = verdadero;` y `x = falso;` son literales lógicos aunque exista una
	// variable con ese nombre (rareza R11, se mantiene).
	if v, ok := valor.(ast.Variable); ok && (v.Nombre == "verdadero" || v.Nombre == "falso") {
		valor = ast.LiteralLogico{Valor: v.Nombre == "verdadero"}
	}

	return ast.Asignacion{Nombre: nombre.Texto, Valor: valor}, nil
}

func (p *parser) expresion() (ast.Expresion, error) {
	izq, err := p.termino()
	if err != nil {
		return nil, err
	}
	for {
		t, ok := p.actual()
		if !ok || (t.Tipo != lexer.Mas && t.Tipo != lexer.Menos) {
			return izq, nil
		}
		p.pos++
		der, err := p.termino()
		if err != nil {
			return nil, err
		}
		izq = ast.Binaria{Operador: t.Texto, Izq: izq, Der: der}
	}
}

func (p *parser) termino() (ast.Expresion, error) {
	izq, err := p.factor()
	if err != nil {
		return nil, err
	}
	for {
		t, ok := p.actual()
		if !ok || (t.Tipo != lexer.Por && t.Tipo != lexer.Entre) {
			return izq, nil
		}
		p.pos++
		der, err := p.factor()
		if err != nil {
			return nil, err
		}
		izq = ast.Binaria{Operador: t.Texto, Izq: izq, Der: der}
	}
}

func (p *parser) factor() (ast.Expresion, error) {
	if t, ok := p.actual(); ok && t.Tipo == lexer.Menos {
		p.pos++
		operando, err := p.factor()
		if err != nil {
			return nil, err
		}
		return ast.Unaria{Operador: "-", Operando: operando}, nil
	}
	return p.primario()
}

func (p *parser) primario() (ast.Expresion, error) {
	t, ok := p.actual()
	if !ok {
		return nil, p.error("se esperaba un valor")
	}

	switch t.Tipo {
	case lexer.LitEntero, lexer.LitReal:
		valor, err := strconv.ParseFloat(t.Texto, 64)
		if err != nil {
			return nil, p.error("número no válido")
		}
		p.pos++
		if t.Tipo == lexer.LitEntero {
			return ast.LiteralEntero{Valor: valor}, nil
		}
		return ast.LiteralReal{Valor: valor}, nil

	case lexer.LitTexto:
		p.pos++
		return ast.LiteralTexto{Valor: t.Texto}, nil

	case lexer.Identificador:
		if t.Texto == "Captura" {
			return nil, p.error("Captura solo puede usarse sola: x = Captura.Tipo();")
		}
		if empiezaConEnie(t.Texto) {
			return nil, p.error("nombre de variable no válido")
		}
		p.pos++
		return ast.Variable{Nombre: t.Texto}, nil

	case lexer.ParenIzq:
		p.pos++
		interior, err := p.expresion()
		if err != nil {
			return nil, err
		}
		if _, err := p.esperar(lexer.ParenDer); err != nil {
			return nil, err
		}
		return ast.Grupo{Interior: interior}, nil
	}

	return nil, p.error("se esperaba un valor")
}
