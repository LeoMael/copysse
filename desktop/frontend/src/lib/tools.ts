// Identidad de cada herramienta en la UI: nombre visible, monograma y tono de color (styles/tools.css).
// Sin logotipos ni marcas registradas: solo dos letras sobre el color de la herramienta.
import type { Caps, Tool } from "../bridge/types";

/** Tonos con color propio en styles/tools.css; "other" usa los neutros. */
export type ToolTone = "claude" | "codex" | "agy" | "opencode" | "other";

export interface ToolMeta {
  /** Nombre para mostrar ("Antigravity", no "agy"). */
  name: string;
  /** Dos letras para el icono. */
  monogram: string;
  tone: ToolTone;
}

const KNOWN: Record<string, ToolMeta> = {
  claude: { name: "Claude Code", monogram: "CC", tone: "claude" },
  codex: { name: "Codex", monogram: "CX", tone: "codex" },
  agy: { name: "Antigravity", monogram: "AG", tone: "agy" },
  opencode: { name: "OpenCode", monogram: "OC", tone: "opencode" },
};

/** Dos letras de un nombre: las iniciales de dos palabras o, si es una sola, sus dos primeras letras. */
export function monogramOf(name: string): string {
  const words = name.trim().split(/[\s_-]+/).filter(Boolean);
  const letters = words.length > 1 ? `${words[0]![0]}${words[1]![0]}` : (words[0] ?? "?").slice(0, 2);
  return letters.toUpperCase();
}

/** Lo que se muestra de una herramienta. Para una desconocida, su nombre del backend (o su id). */
export function toolMeta(id: string, fallbackName = ""): ToolMeta {
  const known = KNOWN[id];
  if (known) return known;
  const name = fallbackName || id;
  return { name, monogram: monogramOf(name), tone: "other" };
}

/** Nombre visible de una herramienta por su id (y el nombre del backend como respaldo). */
export function toolName(id: string, fallbackName = ""): string {
  return toolMeta(id, fallbackName).name;
}

/** Nombre visible de la herramienta `id` buscándola en la lista del backend (si aún no está, por su id). */
export function toolNameIn(tools: Pick<Tool, "id" | "name">[] | undefined, id: string): string {
  return toolName(id, tools?.find((t) => t.id === id)?.name);
}

/** Una herramienta se puede usar para algo si está detectada y tiene la capacidad. */
export function usable(t: Tool, cap: keyof Caps): boolean {
  return t.detected && t.caps[cap];
}

/** Nombres de las herramientas detectadas que pueden hacer algo, en el orden del backend. */
export function namesWith(tools: Tool[], cap: keyof Caps): string[] {
  return tools.filter((t) => usable(t, cap)).map((t) => toolName(t.id, t.name));
}
