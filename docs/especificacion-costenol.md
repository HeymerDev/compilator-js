# Especificación de Costeñol

Este documento describe cómo se comporta Costeñol. Partió del CLI 1.0.2 en JavaScript (`cli/index.js`, `compiler/`, `cli/runtime/`) y es el contrato del CLI en Go (`cli-go/`).

Las secciones 1 a 6 describen el CLI en JavaScript. La versión en Go se comporta igual, salvo las rarezas marcadas como **corregir** en la sección 7 y las diferencias de la sección 9.

Cada comportamiento está respaldado por un caso en [`tests/casos/`](../tests/casos). Para probar cualquier implementación:

```bash
cd cli-go && go test ./...                               # el CLI en Go, sin Node
node tests/ejecutar-pruebas.mjs -- cli-go/costenol.exe   # el binario de Go ya compilado
node tests/ejecutar-pruebas.mjs                          # el CLI en JavaScript (falla 5 casos a propósito)
```

La sección [Rarezas](#7-rarezas) lista los comportamientos que probablemente son bugs y qué se decidió con cada uno.

---

## 1. Uso del CLI

```
costenol <archivo.pqek>
```

| Situación | Salida estándar | Código de salida |
|---|---|---|
| Sin argumento | `Debes enviar un archivo .pqek` | 1 |
| El archivo no existe | Nada (Node imprime el error en stderr) | 1 |
| Hay errores de compilación | Un error por línea, en orden | 1 |
| Programa correcto | Lo que imprima el programa | 0 |
| Error durante la ejecución (ver rareza R6) | Lo impreso hasta ese momento | 1 |

- El programa **se compila completo antes de ejecutarse**. Si hay al menos un error, no se ejecuta ninguna instrucción.
- La compilación **no se detiene en el primer error**: se reportan todos, en orden de línea.
- No se exige la extensión `.pqek`.

## 2. Estructura de un programa

- Un programa es una secuencia de **líneas**; cada línea no vacía es exactamente **una instrucción**.
- Antes de analizar una línea se le quitan los espacios del principio y del final (incluido `\r`, así que funcionan finales de línea de Windows).
- Las líneas vacías se ignoran. Las líneas se numeran desde 1, contando las vacías.
- Una instrucción no puede ocupar varias líneas, ni puede haber dos instrucciones en la misma línea.
- **No hay comentarios.**
- Toda instrucción termina en `;`.

## 3. Elementos léxicos

### Identificadores (nombres de variable)

| Dónde | Patrón aceptado |
|---|---|
| Declaración | `[a-zA-ZñÑ][a-zA-Z0-9]*` |
| Captura, asignación, operaciones | `[a-zA-Z][a-zA-Z0-9]*` |

- Distinguen mayúsculas de minúsculas.
- No admiten `_`, ni tildes, ni `ñ` después de la primera letra.
- La diferencia entre la declaración y el resto es la rareza R2.
- No hay palabras reservadas: se puede declarar una variable llamada `verdadero` o `Mensaje` (rareza R11).

### Tipos

`Entero`, `Real`, `Texto`, `Logico` (sin tilde, con mayúscula inicial).

### Literales

| Literal | Patrón | Tipo |
|---|---|---|
| Entero | `\d+` | Entero |
| Real | `\d+\.\d+` (necesita dígitos a ambos lados del punto) | Real |
| Texto | `"..."` (sin secuencias de escape) | Texto |
| Lógico | `verdadero`, `falso` | Logico |

No hay literales negativos: `-5` se trata como una operación (sección 4.4).

## 4. Instrucciones

Cada línea se intenta reconocer en este orden. La primera que coincide decide; si ninguna coincide, el error es `Error sintáctico en línea N`.

### 4.1 Declaración

```
<nombre> <Tipo>;
```

- Patrón exacto: `^([a-zA-ZñÑ][a-zA-Z0-9]*)\s(Entero|Texto|Real|Logico);$`.
- Exactamente **un** espacio entre el nombre y el tipo, y ningún espacio antes de `;` (rareza R9).
- La variable queda sin valor: su valor inicial es `null` (rareza R4).
- Declarar dos veces el mismo nombre produce un error, aunque el tipo sea distinto.
- La variable existe desde su línea en adelante. Usarla antes de declararla es "no definida".

Casos: `01`, `02`, `11`, `39`.

### 4.2 Captura

```
<nombre> = Captura.<Tipo>();
```

- Patrón: `^([a-zA-Z][a-zA-Z0-9]*)\s*=\s*Captura\.(Entero|Texto|Real|Logico)\(\);$`.
- La variable debe estar declarada.
- El tipo de la captura debe coincidir con el de la variable.

**En ejecución:**

- Imprime el indicador `> ` (sin salto de línea) y lee una línea de la entrada estándar.
- Convierte lo leído según el tipo:

| Tipo | Conversión | Ejemplos |
|---|---|---|
| Entero | `parseInt` de JavaScript | `"12abc"` → `12`, `"abc"` → `NaN` (rareza R7) |
| Real | `parseFloat` de JavaScript | `"3.75"` → `3.75` |
| Texto | La línea tal cual | |
| Logico | `verdadero` solo si la línea es exactamente `verdadero`; cualquier otra cosa es `falso` | |

- En una terminal interactiva, el Enter del usuario produce el salto de línea. Cuando la entrada viene por tubería no hay eco, así que en las pruebas el indicador `> ` queda pegado a la siguiente salida.

Casos: `05`–`08`, `13`, `19`, `36`, `37`.

### 4.3 Mensaje

```
Mensaje.Texto(<arg>, <arg>, ...);
```

- Patrón: `^Mensaje\.Texto\((.+)\);$`. Debe tener al menos un argumento.
- Cada argumento es un texto entre comillas o el nombre de una variable declarada. No se aceptan expresiones ni números sueltos.
- Los argumentos se separan partiendo por **cada** coma, aunque esté dentro de un texto (rareza R3).
- Es error sintáctico:
  - una cantidad impar de comillas;
  - una coma al final;
  - un argumento vacío (`"a",, x`).

**En ejecución:**

- Concatena los argumentos **sin separador** e imprime una línea.
- Los textos se imprimen sin comillas.
- Los lógicos se imprimen como `verdadero` o `falso`.
- Los números se imprimen con el formato de JavaScript: `10.0` → `10`, `0.1+0.2` → `0.30000000000000004`, `Infinity`, `NaN` (rareza R5).

Casos: `01`, `02`, `18`, `32`, `33`, `43`.

### 4.4 Asignación

```
<nombre> = <expresión>;
```

- Patrón: `^([a-zA-Z][a-zA-Z0-9]*)\s*=\s*(.+);$`. Se permiten espacios antes de `;` porque la expresión se recorta.
- La variable destino debe estar declarada; si no, `Variable 'x' no definida` y no se revisa nada más de la línea.

Después, la expresión se revisa **en este orden**:

1. Una cantidad impar de comillas es error sintáctico.
2. Una cantidad distinta de `(` y `)` es error sintáctico. Solo se cuentan, no se verifica el orden.
3. Si contiene `Captura` pero no es exactamente `Captura.<Tipo>()`, es error sintáctico.
4. Si es un **literal** de texto, real, entero o lógico, su tipo debe ser igual al del destino. Si no, `Tipos incompatibles`. No hay conversión automática: `precio = 10;` con `precio Real` es error (rareza R10).
5. Si es un **nombre de variable**, esta debe estar declarada y ser del mismo tipo que el destino. `r = e` con `r Real` y `e Entero` es error.
6. En cualquier otro caso es una **operación matemática**:
   - Si contiene un texto entre comillas: `No se puede usar Texto en operaciones matemáticas` (y no se sigue revisando).
   - Por cada nombre que aparezca en la expresión:
     - si no está declarado: `Variable 'x' no definida`;
     - si es Texto o Logico: `Variable 'x' incompatible en operación matemática`.
   - Si el destino no es Entero ni Real: `No se puede asignar operación matemática a '<Tipo>'`.
   - Una misma línea puede producir varios de estos errores.

**En ejecución:**

- Los literales y las copias de variable asignan el valor directamente.
- En una operación, cada nombre se reemplaza por su valor como texto y el resultado se evalúa con `eval` de JavaScript.

Esto implica:

- Operadores soportados: `+ - * /` y paréntesis. Por usar `eval`, también funcionan `**`, `%`, `<` y otros operadores de JavaScript (rareza R12).
- `/` siempre es división real, aunque el destino sea Entero (rareza R1).
- **No se valida el tipo del resultado**: un Entero puede quedar con `4.5` (rareza R8).
- La división por cero da `Infinity` o `NaN`, sin error.

Casos: `02`–`04`, `10`, `12`, `14`–`17`, `30`, `34`, `35`, `38`, `40`–`42`, `44`.

## 5. Catálogo de mensajes de error

`N` es el número de línea.

| Mensaje | Cuándo |
|---|---|
| `Error sintáctico en línea N` | La línea no coincide con ninguna instrucción, o tiene comillas, paréntesis, comas o capturas mal formadas |
| `Error en línea N: La variable 'x' ya fue declarada` | Declaración repetida |
| `Error en línea N: Variable 'x' no definida` | Uso de una variable no declarada (captura, mensaje, asignación u operación) |
| `Error en línea N: La captura no corresponde al tipo 'T'` | `Captura.X()` distinto del tipo T de la variable |
| `Error en línea N: Tipos incompatibles` | Literal o variable de otro tipo asignado al destino |
| `Error en línea N: No se puede usar Texto en operaciones matemáticas` | Texto entre comillas dentro de una operación |
| `Error en línea N: Variable 'x' incompatible en operación matemática` | Variable Texto o Logico dentro de una operación |
| `Error en línea N: No se puede asignar operación matemática a 'T'` | Operación asignada a una variable Texto o Logico |

## 6. Modelo de ejecución

- Una sola tabla global de variables: nombre → (tipo, valor). No hay ámbitos.
- Las instrucciones se ejecutan de arriba abajo, sin saltos ni ciclos.
- Las declaraciones no hacen nada en ejecución.

## 7. Rarezas

Cada fila es un comportamiento del CLI en JavaScript que probablemente no es intencional. En la columna **Decisión**:

- **mantener**: el CLI en Go lo copia tal cual, por ahora;
- **corregir**: el CLI en Go cambia, y el `.esperado` del caso refleja el comportamiento nuevo.

Las que se mantienen son decisiones de diseño del lenguaje pendientes; para corregir una, se cambia el CLI en Go y su `.esperado`.

| # | Caso | Comportamiento actual | Corrección sugerida | Decisión |
|---|---|---|---|---|
| R1 | `30` | `x Entero; x = 5 / 2;` guarda `2.5` | División entera (`2`) cuando ambos lados son Entero || mantener |
| R2 | `31` | `ñame Entero;` se acepta, pero `ñame = 5;` es error sintáctico | Un solo patrón de identificador en todo el lenguaje, con `ñ` en cualquier posición || mantener |
| R3 | `32` | `Mensaje.Texto("Hola, mundo");` es error sintáctico porque se parte por la coma | Que el lexer reconozca el texto completo entre comillas || **corregir** |
| R4 | `33` | Una variable declarada y nunca asignada se imprime como `null` | Error de compilación ("variable sin valor") o un valor por defecto (`0`, `""`, `falso`) || mantener |
| R5 | `34`, `40` | Números con formato de JavaScript: `0.30000000000000004`, `10.0` → `10`, `Infinity`, `NaN` | Definir un formato propio (por ejemplo, Real siempre con decimales) y que dividir por cero sea un error || mantener |
| R6 | `35` | Con variables `a` y `ab`, `r = a + ab;` hace fallar el programa a mitad de ejecución, porque el reemplazo de texto convierte `ab` en `1b` | Desaparece con un AST: cada variable es un nodo, no texto || **corregir** |
| R7 | `36` | `Captura.Entero()` con `abc` da `NaN`; con `12abc` da `12` | Error de ejecución claro ("se esperaba un Entero") o volver a pedir el dato || mantener |
| R8 | `42` | `e Entero; e = r * 3;` (con `r` Real) guarda `4.5` en un Entero | Verificar el tipo resultante: Entero con Real da Real, y no se puede asignar a un Entero || **corregir** |
| R9 | `39` | `x  Entero;` (dos espacios) y `y Entero ;` son error, pero `z = 1 ;` no. `Mensaje.Texto(z) ;` es error | Que los espacios no importen (los ignora el lexer) || **corregir** |
| R10 | `38` | `precio Real; precio = 10;` es `Tipos incompatibles` | Permitir que un Entero se convierta a Real || mantener |
| R11 | `41` | Se puede declarar `verdadero Entero;`; luego `x = verdadero;` usa el literal, no la variable | Palabras reservadas: `verdadero`, `falso`, `Captura`, `Mensaje` y los tipos || mantener |
| R12 | `44` | `**`, `%` y `<` funcionan por `eval`; `z Entero; z = 1 < 2;` guarda `verdadero` en un Entero | Soportar solo los operadores definidos, o agregarlos formalmente con sus tipos || **corregir** |
| R13 | `05` | Con entrada por tubería el indicador `> ` no lleva salto de línea | Probablemente mantener; es lo normal en un CLI || mantener |

Cómo queda cada corrección en el CLI en Go:

- **R3:** `Mensaje.Texto("Hola, mundo");` imprime `Hola, mundo`.
- **R6:** `r = a + ab;` funciona; cada variable es un nodo del AST.
- **R8:** una operación que usa un Real (variable o literal) no se puede asignar a un Entero: `Tipos incompatibles`. La división de dos Enteros sigue dando decimales (R1 se mantiene).
- **R9:** los espacios no importan: `x  Entero;`, `y Entero ;` y `Mensaje.Texto(z) ;` son válidos.
- **R12:** solo existen `+ - * /`, el menos unario y los paréntesis; `**`, `%` o `<` son error sintáctico.

## 8. Arquitectura del CLI en Go

```
texto ──▶ Lexer ──▶ tokens ──▶ Parser ──▶ AST ──▶ Análisis semántico ──▶ Intérprete
                                                  (tabla de símbolos,    (valores tipados,
                                                   tipos, errores)        Captura, Mensaje)
```

- **Tokens:** `Identificador`, `TipoEntero`/`TipoReal`/`TipoTexto`/`TipoLogico`, `LitEntero`, `LitReal`, `LitTexto`, `Verdadero`, `Falso`, `Captura`, `Mensaje`, `Punto`, `Coma`, `Igual`, `PuntoYComa`, `ParenIzq`, `ParenDer`, `Mas`, `Menos`, `Por`, `Entre`. Cada uno con línea y columna.
- **AST:** `Declaracion(nombre, tipo)`, `Asignacion(nombre, Expr)`, `Captura(nombre, tipo)`, `Mensaje([Expr])`; con `Expr` = literal, variable, unaria (`-`) o binaria (`+ - * /`).
- **Errores:** los textos son los de la sección 5. El lexer y el parser ya calculan la columna; mostrarla es una mejora futura que obliga a actualizar los `.esperado`.
- **Valores en ejecución:** Entero y Real comparten `float64` mientras R1 y R5 se mantengan. Si se corrige R1, conviene pasar Entero a `int64`.

| Paquete | Archivo | Responsabilidad |
|---|---|---|
| `lexer` | `cli-go/internal/lexer/lexer.go` | Texto de una línea → tokens con columna |
| `ast` | `cli-go/internal/ast/ast.go` | Tipos del árbol: sentencias y expresiones |
| `parser` | `cli-go/internal/parser/parser.go` | Tokens → sentencia (descenso recursivo) |
| `semantica` | `cli-go/internal/semantica/semantica.go` | Tabla de símbolos y reglas de tipos |
| `compilador` | `cli-go/internal/compilador/compilador.go` | Une lo anterior línea por línea y junta los errores |
| `interprete` | `cli-go/internal/interprete/interprete.go` | Ejecuta, imprime y captura; imita `parseInt`/`parseFloat` y el formato de números de JavaScript |
| `main` | `cli-go/main.go` | Lee el archivo, compila, ejecuta y decide el código de salida |

## 9. Diferencias menores del CLI en Go

Ningún caso de prueba cubre estas diferencias; vienen de usar un parser real en lugar de expresiones regulares:

- Los errores léxicos y sintácticos de una línea se detectan antes que los semánticos. Con `y` sin declarar, `y = "abc;` es `Error sintáctico` (antes era `Variable 'y' no definida`).
- En `Mensaje.Texto` un argumento que no es texto ni nombre de variable (por ejemplo `5`) es `Error sintáctico` (antes era `Variable '5' no definida`).
- Un nombre que empieza con `ñ` dentro de una operación o como destino de una captura es `Error sintáctico`.
- `x = Captura;` es `Error sintáctico`, igual que cualquier uso de `Captura` fuera de `x = Captura.Tipo();`.
- Si el archivo no existe, el CLI imprime `No se pudo leer el archivo ...` en la salida de error y termina con código 1.
