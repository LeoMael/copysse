// Cómo se enseña una ruta: el nombre destacado y la carpeta en gris (la ruta entera, en el title).
import { baseName } from "../../lib/format";

/** La carpeta que contiene `path` ("" si no tiene). */
export function dirName(path: string): string {
  const name = baseName(path);
  return path.slice(0, path.length - name.length).replace(/[\\/]+$/, "");
}

/** Nombre y carpeta de una ruta, para pintarlos en dos líneas. */
export function splitPath(path: string): { name: string; dir: string } {
  return { name: baseName(path) || path, dir: dirName(path) };
}
