# Plan: rama `go` con Costeñol solo en Go

## Decisiones tomadas

| Tema | Decisión |
|---|---|
| Base de la rama | Se crea desde `main`; un commit borra todo lo de JavaScript, así el historial del proyecto se conserva |
| IDE web | Sale de esta rama y queda en `main`. Más adelante se puede conectar al compilador en Go vía WebAssembly |
| Distribución | `go install` y binarios publicados en GitHub Releases por un workflow al crear un tag `v*` |
| Commits | Claude hace los cambios de cada paso y propone el mensaje; tú haces el commit |
| Comportamiento | Igual al de `cli-go/` en `spec/costenol`: los 33 casos de referencia son el contrato |
| Dependencias | Ninguna fuera de la biblioteca estándar de Go; no se instala nada más |
| Idioma | **El código va en inglés**; en español solo queda el lenguaje Costeñol (ver abajo) |

La rama `spec/costenol` queda como referencia y no se toca.

## Idioma: qué va en inglés y qué en español

| En inglés | En español (es el lenguaje Costeñol) |
|---|---|
| Paquetes, archivos `.go`, tipos, funciones, variables y constantes | Palabras del lenguaje: `Entero`, `Real`, `Texto`, `Logico`, `verdadero`, `falso`, `Mensaje.Texto`, `Captura.*` |
| Comentarios del código y nombres de las pruebas | Mensajes que imprime el CLI: `Error en línea N: ...`, `Debes enviar un archivo .pqek` |
| Nombres de carpetas y archivos de prueba (`testdata/cases/*.input`, `*.expected`) | Contenido de los programas `.pqek` de prueba y de ejemplo |
| Flags del CLI (`--version`, `--help`) y de las pruebas (`-update`) | |
| Mensajes de commit y workflows de GitHub | |

**Documentación:** el README y la especificación siguen en español, porque están dirigidos a quien usa el lenguaje. Si prefieres que vayan en inglés, se cambia en los pasos 11 y 12.

## Estructura final

```
.
├── cmd/
│   └── costenol/
│       ├── main.go              # arguments, file reading, exit code
│       └── main_test.go         # runs testdata/cases (golden tests)
├── internal/
│   ├── token/token.go           # token kinds and position (line, column)
│   ├── lexer/                   # text → tokens            (+ lexer_test.go)
│   ├── ast/ast.go               # statements and expressions
│   ├── parser/                  # tokens → AST              (+ parser_test.go)
│   ├── diag/                    # diagnostics: line, column, message
│   ├── checker/                 # symbol table and types   (+ checker_test.go)
│   ├── compiler/                # pipeline of all stages   (+ fuzz_test.go)
│   └── interpreter/
│       ├── interpreter.go       # execution, Mensaje, Captura
│       ├── jscompat.go          # JavaScript-style parseInt, parseFloat and number format
│       └── interpreter_test.go
├── testdata/cases/              # the 33 cases: .pqek / .input / .expected
├── examples/                    # hola.pqek and the README example
├── docs/spec.md                 # especificación (en español)
├── .github/workflows/
│   ├── ci.yml                   # gofmt, go vet, go test on Windows and Linux
│   └── release.yml              # on tag v*, build and publish binaries
├── .gitignore
├── go.mod                       # module github.com/HeymerDev/compilator-js
├── LICENSE                      # MIT, como decía package.json
└── README.md                    # reescrito para Go (en español)
```

### Equivalencia con los nombres de `cli-go/`

| `cli-go/` (español) | Rama `go` (inglés) |
|---|---|
| `lexer.Analizar`, `Tipo`, `Columna` | `lexer.Tokenize`, `token.Kind`, `Pos.Column` |
| `parser.AnalizarLinea` | `parser.ParseLine` |
| `ast.Declaracion`, `Captura`, `Mensaje`, `Asignacion` | `ast.Declaration`, `Capture`, `Print`, `Assignment` |
| `ast.TipoDato` (`Entero`, `Real`...) | `ast.Type` (`TypeInt`, `TypeReal`, `TypeText`, `TypeBool`); el texto sigue siendo `"Entero"`, etc. |
| `semantica.Verificar`, `Tabla` | `checker.Check`, `SymbolTable` |
| `compilador.Compilar` | `compiler.Compile` |
| `interprete.Nuevo`, `Ejecutar`, `FormatearNumero` | `interpreter.New`, `Run`, `FormatNumber` |
| `tests/casos/*.entrada`, `*.esperado` | `testdata/cases/*.input`, `*.expected` |
| Separador `--- codigo de salida: N` | `--- exit code: N` |

## Qué mejora respecto a `cli-go/`

- **Estructura estándar de Go:** el comando está en `cmd/costenol` y el módulo en la raíz, así se instala con `go install github.com/HeymerDev/compilator-js/cmd/costenol@latest`.
- **Sin Node:** el script `tests/ejecutar-pruebas.mjs` se reemplaza por la prueba de Go. `go test ./cmd/costenol -update` regenera los `.expected`.
- **Paquete `token` propio:** el lexer y el parser comparten los tipos sin depender uno del otro.
- **Errores con posición:** `diag` guarda línea y columna. El texto que se imprime no cambia, para seguir pasando las pruebas; mostrar la columna queda como mejora futura.
- **Las imitaciones de JavaScript aisladas en `jscompat.go`:** cuando se decidan las rarezas R1, R5 y R7, se cambia un solo archivo.
- **Pruebas por paquete:** lexer, parser, checker e intérprete tienen pruebas propias, además de los 33 casos de punta a punta.
- **Fuzzing nativo de Go:** `go test -fuzz` busca entradas que hagan fallar el compilador, sin instalar nada.
- **`costenol --version`:** el workflow de release le pone la versión del tag al compilar.

## Pasos

Cada paso deja el proyecto compilando y con `go vet`, `gofmt -l` y `go test ./...` limpios. Al final de cada paso te paso el mensaje de commit, en inglés.

| # | Paso | Archivos | Commit propuesto |
|---|---|---|---|
| 0 | **(tú)** Hacer el commit de la corrección del BOM en `spec/costenol` y guardar tu cambio de `hola.pqek` (commit o `git stash`). Sin esto git no deja cambiar de rama | | `fix(go): escape the BOM as '﻿' instead of a literal character` |
| 1 | Crear la rama `go` desde `main` | | (sin commit) |
| 2 | Borrar el CLI en JS y la IDE web | `cli/`, `compiler/`, `runtime/`, `editor.js`, `resize.js`, `script.js`, `style.css`, `view.html` | `chore: remove the JavaScript CLI and web IDE from the Go branch` |
| 3 | Módulo Go, tokens y AST | `go.mod`, `internal/token`, `internal/ast` | `feat: add Go module with tokens and AST` |
| 4 | Lexer y sus pruebas | `internal/lexer` | `feat(lexer): tokenize Costeñol source lines` |
| 5 | Parser y sus pruebas | `internal/parser` | `feat(parser): build the AST with recursive descent` |
| 6 | Diagnósticos y checker, con pruebas | `internal/diag`, `internal/checker` | `feat(checker): validate variables and types` |
| 7 | Compilador que une las etapas | `internal/compiler` | `feat(compiler): wire lexer, parser and checker together` |
| 8 | Intérprete, imitaciones de JS y pruebas | `internal/interpreter` | `feat(interpreter): run Costeñol programs` |
| 9 | Comando `costenol` y casos de referencia (copiados y renombrados desde `spec/costenol`) | `cmd/costenol`, `testdata/cases` | `feat(cli): add costenol command and golden tests` |
| 10 | Fuzzing del compilador | `internal/compiler/fuzz_test.go` | `test: add compiler fuzz test` |
| 11 | Especificación y ejemplos | `docs/spec.md`, `examples/` | `docs: add language spec and examples` |
| 12 | README nuevo, LICENSE y `.gitignore` de Go | `README.md`, `LICENSE`, `.gitignore` | `docs: rewrite README for the Go version` |
| 13 | Workflow de CI | `.github/workflows/ci.yml` | `ci: run format, vet and tests on every push` |
| 14 | Workflow de releases | `.github/workflows/release.yml` | `ci: publish binaries on version tags` |

### Verificación final

- `go test ./...` con los 33 casos de referencia en verde.
- `go test -fuzz=FuzzCompile -fuzztime=30s ./internal/compiler`, sin fallos.
- Compilar `costenol.exe` y probar a mano `examples/hola.pqek` con entrada interactiva, que es lo único que las pruebas automáticas no cubren.
- Los workflows de GitHub solo se pueden probar al hacer push. Eso lo decides tú.

## Pendiente para después (fuera de este plan)

- **Renombrar el repositorio:** `compilator-js` ya no describe el proyecto. Si se renombra (por ejemplo a `costenol`), solo cambia la línea `module` de `go.mod` y las rutas de importación. GitHub redirige el nombre viejo.
- **Decidir las rarezas que se mantienen:** R1, R2, R4, R5, R7, R10, R11 y R13.
- **WebAssembly para la IDE web:** se compila con `GOOS=js GOARCH=wasm`.
- **Mostrar la columna en los mensajes de error.**
