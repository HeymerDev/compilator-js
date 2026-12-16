package interpreter

import (
	"errors"
	"strings"
	"testing"

	"github.com/HeymerDev/compilator-js/internal/compiler"
)

// run compiles src, runs it with the given input and returns the output.
func run(t *testing.T, src, input string) string {
	t.Helper()
	prog, diags := compiler.Compile(src)
	if len(diags) > 0 {
		t.Fatalf("compile errors: %v", diags)
	}
	var out strings.Builder
	if err := New(strings.NewReader(input), &out).Run(prog); err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	return out.String()
}

func lines(ls ...string) string { return strings.Join(ls, "\n") }

func TestRun(t *testing.T) {
	tests := []struct {
		name  string
		src   string
		input string
		want  string
	}{
		{
			name: "print texts and variables of every type",
			src: lines(
				"e Entero;", "r Real;", "t Texto;", "l Logico;", "f Logico;",
				"e = 18;", "r = 10.5;", `t = "Heymer";`, "l = verdadero;", "f = falso;",
				`Mensaje.Texto("e=", e, " r=", r, " t=", t, " l=", l, " f=", f);`,
			),
			want: "e=18 r=10.5 t=Heymer l=verdadero f=falso\n",
		},
		{
			name: "copy a variable",
			src:  lines("a Entero;", "b Entero;", "a = 42;", "b = a;", "a = 1;", "Mensaje.Texto(a, b);"),
			want: "142\n",
		},
		{
			name: "arithmetic with precedence, parentheses and unary minus",
			src: lines(
				"a Entero;", "b Entero;", "r Entero;", "a = 10;", "b = 3;",
				"r = a + b * 2;", `Mensaje.Texto(r);`,
				"r = (a + b) * 2;", `Mensaje.Texto(r);`,
				"r = a - b - 1;", `Mensaje.Texto(r);`,
				"r = -a + -(-b);", `Mensaje.Texto(r);`,
			),
			want: "16\n26\n6\n-7\n",
		},
		{
			name: "a variable that contains another variable's name (quirk R6, fixed)",
			src:  lines("a Entero;", "ab Entero;", "r Entero;", "a = 1;", "ab = 10;", "r = a + ab;", "Mensaje.Texto(r);"),
			want: "11\n",
		},
		{
			name: "division keeps decimals (quirk R1) and divides by zero like JavaScript",
			src:  lines("x Entero;", "y Entero;", "z Entero;", "x = 5 / 2;", "y = 1 / 0;", "z = 0 / 0;", `Mensaje.Texto(x, " ", y, " ", z);`),
			want: "2.5 Infinity NaN\n",
		},
		{
			name: "real numbers use the JavaScript format (quirk R5)",
			src:  lines("x Real;", "x = 0.1 + 0.2;", "Mensaje.Texto(x);", "x = 10.0;", "Mensaje.Texto(x);"),
			want: "0.30000000000000004\n10\n",
		},
		{
			name: "a variable without a value prints null and counts as 0 (quirk R4)",
			src:  lines("x Entero;", "y Entero;", "Mensaje.Texto(x);", "y = x + 1;", "Mensaje.Texto(y);"),
			want: "null\n1\n",
		},
		{
			name:  "captures of every type",
			src:   lines("e Entero;", "r Real;", "t Texto;", "l Logico;", "e = Captura.Entero();", "r = Captura.Real();", "t = Captura.Texto();", "l = Captura.Logico();", `Mensaje.Texto(e, "|", r, "|", t, "|", l);`),
			input: "5\n3.75\nhola costa\nverdadero\n",
			want:  "> > > > 5|3.75|hola costa|verdadero\n",
		},
		{
			name:  "captures accept Windows line endings",
			src:   lines("t Texto;", "t = Captura.Texto();", `Mensaje.Texto("[", t, "]");`),
			input: "hola\r\n",
			want:  "> [hola]\n",
		},
		{
			name:  "invalid captured numbers and booleans (quirk R7)",
			src:   lines("x Entero;", "y Entero;", "l Logico;", "x = Captura.Entero();", "y = Captura.Entero();", "l = Captura.Logico();", `Mensaje.Texto(x, " ", y, " ", l);`),
			input: "abc\n12abc\nsi\n",
			want:  "> > > NaN 12 falso\n",
		},
		{
			name:  "missing input reads an empty line",
			src:   lines("t Texto;", "e Entero;", "t = Captura.Texto();", "e = Captura.Entero();", `Mensaje.Texto("[", t, "] ", e);`),
			input: "",
			want:  "> > [] NaN\n",
		},
		{
			name: "messages and prompts keep their order",
			src: lines(
				"n Texto;", `Mensaje.Texto("¿Nombre?");`, "n = Captura.Texto();", `Mensaje.Texto("Hola ", n);`,
			),
			input: "Ana\n",
			want:  "¿Nombre?\n> Hola Ana\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := run(t, tt.src, tt.input); got != tt.want {
				t.Errorf("output:\n got: %q\nwant: %q", got, tt.want)
			}
		})
	}
}

// promptWatcher fails the test if a capture reads input before the prompt
// has been written, which would leave an interactive user without a prompt.
type promptWatcher struct {
	t   *testing.T
	out *strings.Builder
}

func (r promptWatcher) Read(p []byte) (int, error) {
	if !strings.HasSuffix(r.out.String(), Prompt) {
		r.t.Errorf("input read before the prompt was shown; output so far: %q", r.out.String())
	}
	return copy(p, "7\n"), nil
}

func TestCapturePromptIsShownBeforeReading(t *testing.T) {
	prog, _ := compiler.Compile(lines(`Mensaje.Texto("Edad:");`, "e Entero;", "e = Captura.Entero();"))
	var out strings.Builder
	if err := New(promptWatcher{t, &out}, &out).Run(prog); err != nil {
		t.Fatal(err)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestRunReportsWriteErrors(t *testing.T) {
	prog, _ := compiler.Compile(`Mensaje.Texto("hola");`)
	if err := New(strings.NewReader(""), failingWriter{}).Run(prog); err == nil {
		t.Error("Run should return the error of the output writer")
	}
}

func TestFormat(t *testing.T) {
	tests := []struct {
		in   Value
		want string
	}{
		{nil, "null"},
		{true, "verdadero"},
		{false, "falso"},
		{float64(7), "7"},
		{"texto", "texto"},
	}
	for _, tt := range tests {
		if got := Format(tt.in); got != tt.want {
			t.Errorf("Format(%#v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
