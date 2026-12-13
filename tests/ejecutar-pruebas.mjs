#!/usr/bin/env node

// Pruebas de referencia de Costeñol.
//
// Ejecuta cada programa de tests/casos/*.pqek con un CLI de Costeñol y compara
// su salida estándar y su código de salida con el archivo .esperado.
// No depende del lenguaje en que esté escrito el CLI: sirve igual para la
// versión en JavaScript, en Go o en Rust.
//
// Los .esperado siguen la especificación (docs/especificacion-costenol.md). El
// CLI en JavaScript falla a propósito los 5 casos de rarezas corregidas
// (32, 35, 39, 42 y 44).
//
// Uso:
//   node tests/ejecutar-pruebas.mjs -- cli-go/costenol.exe  -> prueba el CLI en Go
//   node tests/ejecutar-pruebas.mjs                  -> prueba el CLI en JavaScript (node cli/index.js)
//   node tests/ejecutar-pruebas.mjs --actualizar     -> regenera los .esperado con el CLI elegido
//   node tests/ejecutar-pruebas.mjs --filtro rareza  -> solo los casos cuyo nombre contiene "rareza"
//
// Por cada caso NN-nombre.pqek:
//   NN-nombre.entrada   (opcional) lo que se escribe por teclado, una línea por Captura
//   NN-nombre.esperado  salida estándar esperada y, al final, el código de salida
//
// La salida de error (stderr) no se compara.

import fs from "fs";
import path from "path";
import { spawnSync } from "child_process";
import { fileURLToPath } from "url";

const dirPruebas = path.dirname(fileURLToPath(import.meta.url));
const raiz = path.resolve(dirPruebas, "..");
const dirCasos = path.join(dirPruebas, "casos");

const args = process.argv.slice(2);
const actualizar = args.includes("--actualizar");
const indiceFiltro = args.indexOf("--filtro");
const filtro = indiceFiltro >= 0 ? args[indiceFiltro + 1] : null;
const indiceSeparador = args.indexOf("--");
const comando =
  indiceSeparador >= 0
    ? args.slice(indiceSeparador + 1)
    : [process.execPath, path.join("cli", "index.js")];

if (comando.length === 0) {
  console.error("Falta el comando después de --");
  process.exit(2);
}

// Una ruta relativa como ./cli-go/costenol.exe se resuelve desde donde se
// ejecuta este script, no desde la raíz del repositorio.
if (/[\\/]/.test(comando[0]) && fs.existsSync(comando[0])) {
  comando[0] = path.resolve(comando[0]);
}

function normalizar(texto) {
  return texto.replace(/\r\n/g, "\n");
}

function formatear(salida, codigo) {
  return `${normalizar(salida)}--- codigo de salida: ${codigo}\n`;
}

const casos = fs
  .readdirSync(dirCasos)
  .filter((archivo) => archivo.endsWith(".pqek"))
  .filter((archivo) => !filtro || archivo.includes(filtro))
  .sort();

let aprobados = 0;
const fallidos = [];

for (const archivo of casos) {
  const nombre = archivo.slice(0, -".pqek".length);
  const rutaEntrada = path.join(dirCasos, `${nombre}.entrada`);
  const rutaEsperado = path.join(dirCasos, `${nombre}.esperado`);
  const entrada = fs.existsSync(rutaEntrada)
    ? fs.readFileSync(rutaEntrada, "utf-8")
    : "";

  // Ruta relativa a la raíz para que los mensajes no dependan de la máquina.
  const rutaPrograma = path.join("tests", "casos", archivo);

  const resultado = spawnSync(comando[0], [...comando.slice(1), rutaPrograma], {
    cwd: raiz,
    input: entrada,
    encoding: "utf-8",
    timeout: 10000,
  });

  if (resultado.error) {
    console.error(`No se pudo ejecutar ${comando.join(" ")}: ${resultado.error.message}`);
    process.exit(2);
  }

  const obtenido = formatear(resultado.stdout, resultado.status);

  if (actualizar) {
    fs.writeFileSync(rutaEsperado, obtenido);
    console.log(`actualizado  ${nombre}`);
    continue;
  }

  if (!fs.existsSync(rutaEsperado)) {
    fallidos.push({ nombre, motivo: "no existe el archivo .esperado" });
    continue;
  }

  const esperado = normalizar(fs.readFileSync(rutaEsperado, "utf-8"));

  if (obtenido === esperado) {
    aprobados++;
    console.log(`ok     ${nombre}`);
  } else {
    fallidos.push({ nombre, esperado, obtenido });
    console.log(`FALLA  ${nombre}`);
  }
}

if (actualizar) {
  process.exit(0);
}

for (const fallo of fallidos) {
  console.log(`\n=== ${fallo.nombre} ===`);
  if (fallo.motivo) {
    console.log(fallo.motivo);
    continue;
  }
  console.log("--- esperado ---");
  process.stdout.write(fallo.esperado);
  console.log("--- obtenido ---");
  process.stdout.write(fallo.obtenido);
}

console.log(`\n${aprobados}/${casos.length} casos aprobados`);

process.exit(fallidos.length > 0 ? 1 : 0);
