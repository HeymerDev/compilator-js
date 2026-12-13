// Package compilador une el lexer, el parser y el análisis semántico: recibe
// el código fuente completo y devuelve las sentencias o todos los errores.
package compilador

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/HeymerDev/compilator-js/cli-go/internal/ast"
	"github.com/HeymerDev/compilator-js/cli-go/internal/lexer"
	"github.com/HeymerDev/compilator-js/cli-go/internal/parser"
	"github.com/HeymerDev/compilator-js/cli-go/internal/semantica"
)

// Compilar analiza el programa completo. No se detiene en el primer error:
// devuelve todos, en orden de línea, con el formato del CLI original.
func Compilar(codigo string) ([]ast.Sentencia, []string) {
	var sentencias []ast.Sentencia
	var errores []string
	tabla := semantica.Tabla{}

	for i, linea := range strings.Split(codigo, "\n") {
		numero := i + 1
		linea = strings.TrimFunc(linea, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' })
		if linea == "" {
			continue
		}

		tokens, err := lexer.Analizar(linea)
		var sentencia ast.Sentencia
		if err == nil {
			sentencia, err = parser.AnalizarLinea(tokens)
		}
		if err != nil {
			errores = append(errores, fmt.Sprintf("Error sintáctico en línea %d", numero))
			continue
		}

		problemas := semantica.Verificar(sentencia, tabla)
		for _, p := range problemas {
			errores = append(errores, fmt.Sprintf("Error en línea %d: %s", numero, p))
		}
		sentencias = append(sentencias, sentencia)
	}

	return sentencias, errores
}
