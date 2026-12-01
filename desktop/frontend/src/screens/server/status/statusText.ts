// El estado del servidor en palabras del usuario (sin React: se prueba aparte).
import type { CopysseState, ServerStatus } from "../../../bridge/sessionTypes";
import { formatSize } from "../../../lib/format";
import type { StatusTone } from "../../../lib/status";

/** Una ficha: qué es, cómo está y un detalle. */
export interface StatusTile {
  name: string;
  value: string;
  tone: StatusTone;
  detail: string;
}

const COPYSSE: Record<CopysseState, { value: string; tone: StatusTone }> = {
  missing: { value: "No está", tone: "warn" },
  outdated: { value: "Antiguo", tone: "warn" },
  unknown: { value: "No se sabe qué versión es", tone: "warn" },
  current: { value: "Al día", tone: "ok" },
  newer: { value: "Más nuevo que el de aquí", tone: "ok" },
};

/** El copysse de allí frente al de aquí. */
export function copysseTile({ copysse: c }: ServerStatus): StatusTile {
  const there = c.version ? `allí ${c.version}` : "";
  return { name: "copysse", ...(COPYSSE[c.state] ?? COPYSSE.unknown), detail: [there, c.here && `aquí ${c.here}`].filter(Boolean).join(" · ") };
}

/** «Instalar», «Actualizar» o nada, según haga falta. */
export function updateLabel({ copysse: c }: ServerStatus): string {
  if (!c.needsUpdate) return "";
  return c.state === "missing" ? "Instalar" : "Actualizar";
}

function userTile(s: ServerStatus): StatusTile {
  const name = `Usuario ${s.user}`;
  if (s.canRoot) return { name, value: "Puede hacerse root", tone: "warn", detail: "Un agente que trabaje allí podría usarlo." };
  if (s.dedicated) return { name, value: "Dedicado a copysse", tone: "ok", detail: "Sin administrador." };
  return { name, value: "No consta como dedicado", tone: "muted", detail: "Un agente que trabaje allí podrá leer todo lo suyo." };
}

const program = (name: string, version: string, why: string): StatusTile =>
  (version ? { name, value: "Instalado", tone: "ok", detail: version } : { name, value: "No está", tone: "muted", detail: why });

/** Todas las fichas menos copysse. */
export function statusTiles(s: ServerStatus): StatusTile[] {
  return [
    userTile(s),
    program("Claude Code", s.claude, "Solo hace falta para pasarle trabajo de Claude Code."),
    program("Codex", s.codex, "Solo hace falta para pasarle trabajo de Codex."),
    program("tmux", s.tmux, "Hace falta para pasarle trabajo."),
    program("git", s.git, "Hace falta para pasarle un repositorio."),
    s.free < 0 ? { name: "Espacio", value: "No se sabe", tone: "muted", detail: "" } : { name: "Espacio", value: `${formatSize(s.free)} libres`, tone: "ok", detail: "" },
  ];
}
