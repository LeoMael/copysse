// InspectBundle simulado: resumen del paquete sin instalar nada.
import type { BundleSummary } from "../types";
import { imported, PKG_CWD } from "./sessionOps";

export function inspectBundle(path: string): BundleSummary {
  if (!path.endsWith(".copysse")) throw { message: "El archivo no es un paquete .copysse." };
  if (path.includes("roto")) throw { message: "El paquete está dañado: la suma de comprobación no coincide." };
  const fromOther = path.includes("otro-equipo");
  const tool = path.includes("agy") ? "agy" : "claude";
  return {
    tool,
    sourceHost: fromOther ? "portatil-ana" : "sobremesa-mael",
    sourceOS: fromOther ? "darwin/arm64" : "linux/amd64",
    createdAt: "2026-11-12T18:05:00Z",
    sessions: imported(PKG_CWD).map(({ id, title, size }) => ({ id, title, size })),
    hasMemory: true,
    hasCheckpoints: false,
    lines: [
      { kind: "ok", text: "Paquete íntegro: sumas de comprobación verificadas." },
      ...(fromOther ? [{ kind: "warn" as const, text: `Las sesiones se crearon en ${PKG_CWD}.` }] : []),
    ],
  };
}
