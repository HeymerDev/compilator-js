// Package semantica valida tipos y variables de cada sentencia, en orden,
// llenando la tabla de símbolos.
package semantica

import (
	"fmt"

	"github.com/HeymerDev/compilator-js/cli-go/internal/ast"
)

// Tabla guarda el tipo de cada variable declarada.
type Tabla map[string]ast.TipoDato

// Verificar revisa una sentencia y devuelve sus errores (sin el prefijo
// "Error en línea N: "). Una declaración válida se agrega a la tabla.
func Verificar(s ast.Sentencia, tabla Tabla) []string {
	switch s := s.(type) {
	case ast.Declaracion:
		if _, existe := tabla[s.Nombre]; existe {
			return []string{fmt.Sprintf("La variable '%s' ya fue declarada", s.Nombre)}
		}
		tabla[s.Nombre] = s.Tipo
		return nil

	case ast.Captura:
		tipo, existe := tabla[s.Nombre]
		if !existe {
			return []string{noDefinida(s.Nombre)}
		}
		if tipo != s.Tipo {
			return []string{fmt.Sprintf("La captura no corresponde al tipo '%s'", tipo)}
		}
		return nil

	case ast.Mensaje:
		for _, arg := range s.Argumentos {
			if arg.EsVariable {
				if _, existe := tabla[arg.Valor]; !existe {
					return []string{noDefinida(arg.Valor)}
				}
			}
		}
		return nil

	case ast.Asignacion:
		return verificarAsignacion(s, tabla)
	}
	return nil
}

func noDefinida(nombre string) string {
	return fmt.Sprintf("Variable '%s' no definida", nombre)
}

const tiposIncompatibles = "Tipos incompatibles"

func verificarAsignacion(s ast.Asignacion, tabla Tabla) []string {
	destino, existe := tabla[s.Nombre]
	if !existe {
		return []string{noDefinida(s.Nombre)}
	}

	// Un literal o una variable sola deben ser exactamente del tipo destino:
	// no hay conversión de Entero a Real (rareza R10, se mantiene).
	var tipoSimple ast.TipoDato
	switch v := s.Valor.(type) {
	case ast.LiteralEntero:
		tipoSimple = ast.Entero
	case ast.LiteralReal:
		tipoSimple = ast.Real
	case ast.LiteralTexto:
		tipoSimple = ast.Texto
	case ast.LiteralLogico:
		tipoSimple = ast.Logico
	case ast.Variable:
		tipo, existe := tabla[v.Nombre]
		if !existe {
			return []string{noDefinida(v.Nombre)}
		}
		tipoSimple = tipo
	default:
		return verificarOperacion(s.Valor, destino, tabla)
	}

	if tipoSimple != destino {
		return []string{tiposIncompatibles}
	}
	return nil
}

func verificarOperacion(expr ast.Expresion, destino ast.TipoDato, tabla Tabla) []string {
	if contieneTexto(expr) {
		return []string{"No se puede usar Texto en operaciones matemáticas"}
	}

	var errores []string
	hayReal := false

	recorrer(expr, func(e ast.Expresion) {
		switch v := e.(type) {
		case ast.LiteralReal:
			hayReal = true
		case ast.Variable:
			tipo, existe := tabla[v.Nombre]
			switch {
			case !existe:
				errores = append(errores, noDefinida(v.Nombre))
			case tipo == ast.Texto || tipo == ast.Logico:
				errores = append(errores, fmt.Sprintf("Variable '%s' incompatible en operación matemática", v.Nombre))
			case tipo == ast.Real:
				hayReal = true
			}
		}
	})

	switch {
	case destino != ast.Entero && destino != ast.Real:
		errores = append(errores, fmt.Sprintf("No se puede asignar operación matemática a '%s'", destino))
	case destino == ast.Entero && hayReal && len(errores) == 0:
		// Una operación con un Real da un Real, y no cabe en un Entero
		// (rareza R8, corregida). La división de dos Enteros sigue dando
		// decimales (rareza R1, se mantiene).
		errores = append(errores, tiposIncompatibles)
	}

	return errores
}

func contieneTexto(expr ast.Expresion) bool {
	hay := false
	recorrer(expr, func(e ast.Expresion) {
		if _, ok := e.(ast.LiteralTexto); ok {
			hay = true
		}
	})
	return hay
}

// recorrer visita la expresión de izquierda a derecha, en el orden del código.
func recorrer(expr ast.Expresion, visitar func(ast.Expresion)) {
	visitar(expr)
	switch v := expr.(type) {
	case ast.Unaria:
		recorrer(v.Operando, visitar)
	case ast.Binaria:
		recorrer(v.Izq, visitar)
		recorrer(v.Der, visitar)
	case ast.Grupo:
		recorrer(v.Interior, visitar)
	}
}
