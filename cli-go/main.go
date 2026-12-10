// Comando costenol: compila y ejecuta un programa de Costeñol.
//
//	costenol archivo.pqek
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/HeymerDev/compilator-js/cli-go/internal/compilador"
	"github.com/HeymerDev/compilator-js/cli-go/internal/interprete"
)

func main() {
	os.Exit(ejecutar(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// ejecutar devuelve el código de salida: 0 si todo salió bien, 1 si no.
func ejecutar(args []string, entrada io.Reader, salida, salidaError io.Writer) int {
	if len(args) < 1 {
		fmt.Fprintln(salida, "Debes enviar un archivo .pqek")
		return 1
	}

	codigo, err := os.ReadFile(args[0])
	if err != nil {
		fmt.Fprintf(salidaError, "No se pudo leer el archivo '%s': %v\n", args[0], err)
		return 1
	}

	sentencias, errores := compilador.Compilar(string(codigo))
	if len(errores) > 0 {
		w := bufio.NewWriter(salida)
		for _, e := range errores {
			fmt.Fprintln(w, e)
		}
		w.Flush()
		return 1
	}

	if err := interprete.Nuevo(entrada, salida).Ejecutar(sentencias); err != nil {
		fmt.Fprintf(salidaError, "Error de ejecución: %v\n", err)
		return 1
	}
	return 0
}
