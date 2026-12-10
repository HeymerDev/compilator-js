// Package ast define el árbol de sintaxis de Costeñol.
package ast

// TipoDato es uno de los cuatro tipos del lenguaje.
type TipoDato string

const (
	Entero TipoDato = "Entero"
	Real   TipoDato = "Real"
	Texto  TipoDato = "Texto"
	Logico TipoDato = "Logico"
)

// TipoDesdeTexto reconoce el nombre de un tipo.
func TipoDesdeTexto(s string) (TipoDato, bool) {
	switch TipoDato(s) {
	case Entero, Real, Texto, Logico:
		return TipoDato(s), true
	}
	return "", false
}

// Sentencia es una instrucción: hay exactamente una por línea.
type Sentencia interface{ sentencia() }

// Declaracion: `nombre Tipo;`
type Declaracion struct {
	Nombre string
	Tipo   TipoDato
}

// Captura: `nombre = Captura.Tipo();`
type Captura struct {
	Nombre string
	Tipo   TipoDato
}

// Mensaje: `Mensaje.Texto(arg, ...);`
type Mensaje struct {
	Argumentos []Argumento
}

// Argumento de Mensaje.Texto: un texto literal o el nombre de una variable.
type Argumento struct {
	Valor      string
	EsVariable bool
}

// Asignacion: `nombre = expresión;`
type Asignacion struct {
	Nombre string
	Valor  Expresion
}

func (Declaracion) sentencia() {}
func (Captura) sentencia()     {}
func (Mensaje) sentencia()     {}
func (Asignacion) sentencia()  {}

// Expresion es el lado derecho de una asignación.
type Expresion interface{ expresion() }

type LiteralEntero struct{ Valor float64 }
type LiteralReal struct{ Valor float64 }
type LiteralTexto struct{ Valor string }

// LiteralLogico solo aparece cuando la expresión completa es `verdadero` o
// `falso` (rareza R11: no son palabras reservadas).
type LiteralLogico struct{ Valor bool }

type Variable struct{ Nombre string }

// Unaria: `-expresión`.
type Unaria struct {
	Operador string
	Operando Expresion
}

// Binaria: `izq op der` con op en + - * /.
type Binaria struct {
	Operador string
	Izq, Der Expresion
}

// Grupo: una expresión entre paréntesis.
type Grupo struct{ Interior Expresion }

func (LiteralEntero) expresion() {}
func (LiteralReal) expresion()   {}
func (LiteralTexto) expresion()  {}
func (LiteralLogico) expresion() {}
func (Variable) expresion()      {}
func (Unaria) expresion()        {}
func (Binaria) expresion()       {}
func (Grupo) expresion()         {}
