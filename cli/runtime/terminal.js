import fs from "fs";

import readlineSync from "readline-sync";

export function escribirTerminal(texto) {
  console.log(texto);
}

export function limpiarTerminal() {
  console.clear();
}

// Cuando la entrada no viene de una terminal (por ejemplo, desde una tubería
// o desde las pruebas automáticas), readline-sync se queda esperando en
// Windows. En ese caso se lee toda la entrada estándar una sola vez y se
// entrega línea por línea.
let lineasPendientes = null;

function leerLineaDeTuberia() {
  if (lineasPendientes === null) {
    const contenido = fs.readFileSync(0, "utf-8");

    lineasPendientes = contenido.split(/\r?\n/);
  }

  return lineasPendientes.length > 0 ? lineasPendientes.shift() : "";
}

export function esperarEntrada() {
  if (process.stdin.isTTY) {
    return readlineSync.question("> ");
  }

  process.stdout.write("> ");

  return leerLineaDeTuberia();
}
