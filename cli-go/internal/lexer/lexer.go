// Package lexer convierte una línea de Costeñol en tokens.
package lexer

import (
	"fmt"
	"unicode"
)

// Tipo identifica la clase de un token.
type Tipo int

const (
	Identificador Tipo = iota
	LitEntero
	LitReal
	LitTexto
	Punto
	Coma
	Igual
	PuntoYComa
	ParenIzq
	ParenDer
	Mas
	Menos
	Por
	Entre
)

var nombres = map[Tipo]string{
	Identificador: "identificador",
	LitEntero:     "entero",
	LitReal:       "real",
	LitTexto:      "texto",
	Punto:         "'.'",
	Coma:          "','",
	Igual:         "'='",
	PuntoYComa:    "';'",
	ParenIzq:      "'('",
	ParenDer:      "')'",
	Mas:           "'+'",
	Menos:         "'-'",
	Por:           "'*'",
	Entre:         "'/'",
}

func (t Tipo) String() string { return nombres[t] }

// Token es una unidad léxica. Columna cuenta caracteres desde 1.
type Token struct {
	Tipo    Tipo
	Texto   string // para LitTexto, el contenido sin comillas
	Columna int
}

// Error es un error léxico en una columna de la línea.
type Error struct {
	Columna int
	Mensaje string
}

func (e *Error) Error() string { return fmt.Sprintf("columna %d: %s", e.Columna, e.Mensaje) }

var simbolos = map[rune]Tipo{
	'.': Punto,
	',': Coma,
	'=': Igual,
	';': PuntoYComa,
	'(': ParenIzq,
	')': ParenDer,
	'+': Mas,
	'-': Menos,
	'*': Por,
	'/': Entre,
}

// Los identificadores pueden empezar con ñ/Ñ, pero el resto solo admite
// letras ASCII y dígitos (rareza R2 de la especificación, se mantiene).
func esInicioIdentificador(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == 'ñ' || r == 'Ñ'
}

func esParteIdentificador(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || esDigito(r)
}

func esDigito(r rune) bool { return r >= '0' && r <= '9' }

// Analizar convierte una línea (sin salto de línea) en tokens.
func Analizar(linea string) ([]Token, error) {
	runas := []rune(linea)
	var tokens []Token

	for i := 0; i < len(runas); {
		r := runas[i]
		columna := i + 1

		switch {
		case unicode.IsSpace(r):
			i++

		case esInicioIdentificador(r):
			inicio := i
			i++
			for i < len(runas) && esParteIdentificador(runas[i]) {
				i++
			}
			tokens = append(tokens, Token{Identificador, string(runas[inicio:i]), columna})

		case esDigito(r):
			inicio := i
			for i < len(runas) && esDigito(runas[i]) {
				i++
			}
			tipo := LitEntero
			if i+1 < len(runas) && runas[i] == '.' && esDigito(runas[i+1]) {
				tipo = LitReal
				i++
				for i < len(runas) && esDigito(runas[i]) {
					i++
				}
			}
			tokens = append(tokens, Token{tipo, string(runas[inicio:i]), columna})

		case r == '"':
			inicio := i + 1
			i++
			for i < len(runas) && runas[i] != '"' {
				i++
			}
			if i >= len(runas) {
				return nil, &Error{columna, "texto sin cerrar"}
			}
			tokens = append(tokens, Token{LitTexto, string(runas[inicio:i]), columna})
			i++

		default:
			tipo, ok := simbolos[r]
			if !ok {
				return nil, &Error{columna, fmt.Sprintf("carácter inesperado '%c'", r)}
			}
			tokens = append(tokens, Token{tipo, string(r), columna})
			i++
		}
	}

	return tokens, nil
}
