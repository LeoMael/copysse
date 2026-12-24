// Cómo quedó lo subido según dónde fue (el éxito de Llevar).
import type { Destination } from "../../lib/destinations";

/** Quién puede leerlo allí. */
export function readersText(d: Destination, loosePlain: boolean): string {
  if (d.team) return "Va cifrado para el grupo: el servidor no puede leerlo.";
  if (d.plain || (d.kind === "loose" && loosePlain)) return "Va sin cifrar: quien administre el servidor puede leerlo.";
  return d.kind === "loose" ? "Va cifrado: solo se abre con su frase." : "Va cifrado: el servidor no puede leerlo.";
}
