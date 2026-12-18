# Costeñol

Costeñol es un lenguaje de programación experimental inspirado en la cultura costeña colombiana. Este repositorio contiene su compilador e intérprete, escritos en Go.

```pqek
edad Entero;
nombre Texto;

Mensaje.Texto("¿Cuál es tu nombre?");
nombre = Captura.Texto();

Mensaje.Texto("¿Cuál es tu edad?");
edad = Captura.Entero();

edad = edad + 1;

Mensaje.Texto("Hola ", nombre);
Mensaje.Texto("El próximo año tendrás ", edad);
```

```
$ costenol saludo.pqek
¿Cuál es tu nombre?
> Heymer
¿Cuál es tu edad?
> 24
Hola Heymer
El próximo año tendrás 25
```

---

## Instalación

### Con Go

Necesitas [Go](https://go.dev/dl/) 1.22 o superior:

```bash
go install github.com/HeymerDev/compilator-js/cmd/costenol@latest
```

El ejecutable `costenol` queda en la carpeta `bin` de Go (`go env GOPATH`), que debe estar en tu `PATH`.

### Sin Go

Descarga el ejecutable para tu sistema (Windows, Linux o macOS) desde la página de [Releases](https://github.com/HeymerDev/compilator-js/releases) y ponlo en una carpeta de tu `PATH`.

### Desde el código fuente

```bash
git clone https://github.com/HeymerDev/compilator-js.git
cd compilator-js
go build ./cmd/costenol
```

## Uso

```bash
costenol archivo.pqek    # compila y ejecuta un programa
costenol --help          # muestra la ayuda
costenol --version       # muestra la versión
```

Si el programa tiene errores, `costenol` los muestra todos, uno por línea, sin ejecutar nada:

```
Error en línea 5: Tipos incompatibles
Error sintáctico en línea 8
```

Hay más programas de ejemplo en [`examples/`](examples).

---

## El lenguaje

Los archivos de Costeñol usan la extensión `.pqek`. Cada línea es una instrucción y termina en `;`.

### Tipos de datos

| Tipo | Descripción | Ejemplo |
|---|---|---|
| `Entero` | Números enteros | `18` |
| `Real` | Números con decimales | `10.5` |
| `Texto` | Cadenas de texto | `"Hola"` |
| `Logico` | Verdadero o falso | `verdadero`, `falso` |

### Declaración de variables

```pqek
edad Entero;
nombre Texto;
precio Real;
activo Logico;
```

### Asignaciones

```pqek
edad = 18;
nombre = "Heymer";
precio = 10.5;
activo = verdadero;
```

### Operaciones matemáticas

Con `+`, `-`, `*`, `/` y paréntesis, sobre variables `Entero` y `Real`:

```pqek
edad = edad + 1;
precio = (precio + 2.5) * 2;
```

### Captura de datos

Lee un valor escrito en la terminal:

```pqek
edad = Captura.Entero();
nombre = Captura.Texto();
```

### Mostrar mensajes

Imprime textos y variables, uno detrás de otro:

```pqek
Mensaje.Texto("Hola mundo");
Mensaje.Texto("Tu edad es: ", edad);
```

### Validaciones

Antes de ejecutar, el compilador revisa:

- variables no declaradas o declaradas dos veces;
- tipos incompatibles en asignaciones y capturas;
- `Texto` o `Logico` dentro de operaciones matemáticas;
- textos sin cerrar, paréntesis desbalanceados y errores de sintaxis.

La descripción completa del lenguaje, con todos sus casos y rarezas conocidas, está en la [especificación](docs/spec.md).

---

## Desarrollo

```bash
go test ./...                    # todas las pruebas
go test ./cmd/costenol -update   # regenera las salidas esperadas tras un cambio intencional
go vet ./...
gofmt -l .
```

Los casos de prueba de punta a punta están en [`testdata/cases/`](testdata/cases): cada programa `.pqek` tiene su salida esperada (`.expected`) y, si pide datos, su entrada (`.input`).

### Estructura

```
cmd/costenol/          comando costenol
internal/token/        tokens y posiciones
internal/lexer/        texto → tokens
internal/parser/       tokens → árbol de sintaxis
internal/ast/          árbol de sintaxis
internal/checker/      variables y tipos
internal/diag/         mensajes de error
internal/compiler/     une lexer, parser y checker
internal/interpreter/  ejecuta el programa
testdata/cases/        casos de prueba
examples/              programas de ejemplo
docs/spec.md           especificación del lenguaje
```

El código está en inglés; lo que está en español es el lenguaje Costeñol y sus mensajes.

---

## Próximas mejoras

### Lenguaje

- Condicionales y comparaciones.
- Ciclos.
- Funciones.
- Arreglos.
- Operadores lógicos.
- Decidir las rarezas que se mantienen (ver la [sección 7 de la especificación](docs/spec.md#7-rarezas)).

### Compilador

- Mostrar la columna en los mensajes de error.
- Compilar a WebAssembly para usarlo desde el navegador.

### Herramientas

- Extensión de VS Code con resaltado de sintaxis y diagnósticos.
- Volver a conectar la IDE web (en la rama `main`) usando WebAssembly.

---

## Licencia

[MIT](LICENSE)

## Autor

Heymer Meza

Proyecto educativo para aprender sobre compiladores, análisis léxico y sintáctico, intérpretes, diseño de lenguajes y herramientas de desarrollo.
