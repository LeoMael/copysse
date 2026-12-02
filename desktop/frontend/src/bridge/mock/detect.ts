// DetectFile simulado. El backend mira el CONTENIDO; aquí, como no hay archivos de verdad, se
// adivina por el nombre: ".copysse-auth" o "cuenta-…" es una cuenta; "extensiones-…", skills; ".copysse" o
// "conversaciones-…", conversaciones; cualquier otra cosa, desconocido.
import { baseName } from "../../lib/format";
import type { FileKind } from "../types";

export function detectFile(path: string): FileKind {
  const name = baseName(path).toLowerCase();
  if (name.endsWith(".copysse-auth") || name.startsWith("cuenta-")) {
    return { kind: "account", detail: [{ kind: "info", text: "Archivo cifrado con una cuenta (inicio de sesión)." }] };
  }
  if (name.startsWith("extensiones-")) {
    return { kind: "extensions", detail: [{ kind: "info", text: "Paquete de extensiones de claude (skills, commands, agents o reglas)." }, { kind: "info", text: "Creado en portatil-ana el 2026-11-28 10:00." }] };
  }
  if (name.endsWith(".copysse") || name.startsWith("conversaciones-")) {
    return { kind: "conversations", detail: [{ kind: "info", text: "Paquete de conversaciones de copysse." }] };
  }
  return { kind: "unknown", detail: [{ kind: "info", text: `«${baseName(path)}» no es un paquete de conversaciones ni un archivo de cuenta.` }] };
}
