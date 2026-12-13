// Package interprete ejecuta un programa de Costeñol ya validado.
package interprete

import (
	"bufio"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/HeymerDev/compilator-js/cli-go/internal/ast"
)

// Valor en ejecución: nil (sin asignar), float64 (Entero y Real), string o
// bool. Entero y Real comparten float64 para conservar el comportamiento
// actual de la división (rareza R1) y el formato de números (rareza R5).
type Valor any

// Interprete guarda las variables y la entrada/salida del programa.
type Interprete struct {
	variables map[string]Valor
	entrada   *bufio.Reader
	salida    *bufio.Writer
}

// Nuevo crea un intérprete que lee de entrada y escribe en salida.
func Nuevo(entrada io.Reader, salida io.Writer) *Interprete {
	return &Interprete{
		variables: map[string]Valor{},
		entrada:   bufio.NewReader(entrada),
		salida:    bufio.NewWriter(salida),
	}
}

// Ejecutar corre las sentencias en orden.
func (in *Interprete) Ejecutar(sentencias []ast.Sentencia) error {
	defer in.salida.Flush()

	for _, s := range sentencias {
		switch s := s.(type) {
		case ast.Declaracion:
			in.variables[s.Nombre] = nil

		case ast.Captura:
			in.salida.WriteString("> ")
			if err := in.salida.Flush(); err != nil {
				return err
			}
			in.variables[s.Nombre] = convertirEntrada(in.leerLinea(), s.Tipo)

		case ast.Mensaje:
			var b strings.Builder
			for _, arg := range s.Argumentos {
				if arg.EsVariable {
					b.WriteString(FormatearValor(in.variables[arg.Valor]))
				} else {
					b.WriteString(arg.Valor)
				}
			}
			b.WriteByte('\n')
			if _, err := in.salida.WriteString(b.String()); err != nil {
				return err
			}

		case ast.Asignacion:
			in.variables[s.Nombre] = in.evaluar(s.Valor)
		}
	}
	return nil
}

func (in *Interprete) leerLinea() string {
	linea, _ := in.entrada.ReadString('\n')
	linea = strings.TrimSuffix(linea, "\n")
	return strings.TrimSuffix(linea, "\r")
}

func (in *Interprete) evaluar(expr ast.Expresion) Valor {
	switch v := expr.(type) {
	case ast.LiteralTexto:
		return v.Valor
	case ast.LiteralLogico:
		return v.Valor
	case ast.Variable:
		return in.variables[v.Nombre]
	}
	return in.numero(expr)
}

func (in *Interprete) numero(expr ast.Expresion) float64 {
	switch v := expr.(type) {
	case ast.LiteralEntero:
		return v.Valor
	case ast.LiteralReal:
		return v.Valor
	case ast.Variable:
		return aNumero(in.variables[v.Nombre])
	case ast.Grupo:
		return in.numero(v.Interior)
	case ast.Unaria:
		return -in.numero(v.Operando)
	case ast.Binaria:
		izq, der := in.numero(v.Izq), in.numero(v.Der)
		switch v.Operador {
		case "+":
			return izq + der
		case "-":
			return izq - der
		case "*":
			return izq * der
		case "/":
			return izq / der
		}
	}
	return math.NaN()
}

// aNumero imita la conversión de JavaScript: una variable sin valor cuenta
// como 0.
func aNumero(v Valor) float64 {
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

// FormatearValor convierte un valor al texto que imprime Mensaje.Texto.
func FormatearValor(v Valor) string {
	switch v := v.(type) {
	case nil:
		return "null" // rareza R4, se mantiene
	case bool:
		if v {
			return "verdadero"
		}
		return "falso"
	case float64:
		return FormatearNumero(v)
	case string:
		return v
	}
	return ""
}

// FormatearNumero imprime un número como lo hace JavaScript (rareza R5, se
// mantiene): 10.0 → "10", 0.1+0.2 → "0.30000000000000004", 1/0 → "Infinity".
func FormatearNumero(n float64) string {
	switch {
	case math.IsNaN(n):
		return "NaN"
	case math.IsInf(n, 1):
		return "Infinity"
	case math.IsInf(n, -1):
		return "-Infinity"
	case n == 0:
		return "0" // incluye -0
	}

	abs := math.Abs(n)
	if abs >= 1e-6 && abs < 1e21 {
		return strconv.FormatFloat(n, 'f', -1, 64)
	}

	// Notación exponencial: Go escribe "1e+21" y "1.5e-07"; JavaScript
	// escribe "1e+21" y "1.5e-7".
	s := strconv.FormatFloat(n, 'e', -1, 64)
	mantisa, exponente, _ := strings.Cut(s, "e")
	signo := exponente[:1]
	digitos := strings.TrimLeft(exponente[1:], "0")
	if digitos == "" {
		digitos = "0"
	}
	return mantisa + "e" + signo + digitos
}

func convertirEntrada(texto string, tipo ast.TipoDato) Valor {
	switch tipo {
	case ast.Entero:
		return parseInt(texto)
	case ast.Real:
		return parseFloat(texto)
	case ast.Logico:
		return texto == "verdadero"
	}
	return texto
}

func quitarEspaciosIniciales(s string) string {
	return strings.TrimLeftFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == '\uFEFF' })
}

// parseInt imita parseInt de JavaScript sin base: toma el prefijo numérico
// ("12abc" → 12) y devuelve NaN si no hay dígitos (rareza R7, se mantiene).
func parseInt(s string) float64 {
	s = quitarEspaciosIniciales(s)
	signo := 1.0
	if s != "" && (s[0] == '+' || s[0] == '-') {
		if s[0] == '-' {
			signo = -1
		}
		s = s[1:]
	}

	base, digitosValidos := 10.0, "0123456789"
	if len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		base, digitosValidos = 16, "0123456789abcdefABCDEF"
		s = s[2:]
	}

	resultado, hayDigitos := 0.0, false
	for _, r := range s {
		i := strings.IndexRune(digitosValidos, r)
		if i < 0 {
			break
		}
		if i >= 16 {
			i -= 6 // A-F
		}
		resultado = resultado*base + float64(i)
		hayDigitos = true
	}

	if !hayDigitos {
		return math.NaN()
	}
	return signo * resultado
}

var prefijoReal = regexp.MustCompile(`^[+-]?(Infinity|(\d+\.?\d*|\.\d+)([eE][+-]?\d+)?)`)

// parseFloat imita parseFloat de JavaScript: toma el prefijo numérico más
// largo y devuelve NaN si no hay ninguno.
func parseFloat(s string) float64 {
	prefijo := prefijoReal.FindString(quitarEspaciosIniciales(s))
	if prefijo == "" {
		return math.NaN()
	}
	switch strings.TrimLeft(prefijo, "+-") {
	case "Infinity":
		if strings.HasPrefix(prefijo, "-") {
			return math.Inf(-1)
		}
		return math.Inf(1)
	}
	n, err := strconv.ParseFloat(prefijo, 64)
	if err != nil {
		return math.NaN()
	}
	return n
}
