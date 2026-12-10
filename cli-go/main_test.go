package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCasosDeReferencia corre los programas de ../tests/casos y compara la
// salida con los archivos .esperado, igual que tests/ejecutar-pruebas.mjs.
func TestCasosDeReferencia(t *testing.T) {
	dirCasos := filepath.Join("..", "tests", "casos")
	programas, err := filepath.Glob(filepath.Join(dirCasos, "*.pqek"))
	if err != nil || len(programas) == 0 {
		t.Fatalf("no se encontraron casos en %s", dirCasos)
	}

	for _, programa := range programas {
		nombre := strings.TrimSuffix(filepath.Base(programa), ".pqek")

		t.Run(nombre, func(t *testing.T) {
			base := strings.TrimSuffix(programa, ".pqek")

			entrada, err := os.ReadFile(base + ".entrada")
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			esperado, err := os.ReadFile(base + ".esperado")
			if err != nil {
				t.Fatal(err)
			}

			var salida, salidaError bytes.Buffer
			codigo := ejecutar([]string{programa}, bytes.NewReader(entrada), &salida, &salidaError)

			obtenido := fmt.Sprintf("%s--- codigo de salida: %d\n", salida.String(), codigo)
			quiere := strings.ReplaceAll(string(esperado), "\r\n", "\n")
			if obtenido != quiere {
				t.Errorf("salida distinta\n--- esperado ---\n%s--- obtenido ---\n%s", quiere, obtenido)
			}
		})
	}
}
