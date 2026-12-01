// Las extensiones (skills, comandos, agentes, reglas…) en palabras del usuario. Sin React: se prueba aparte.
import type { ExtItem, ExtKind, ExtOrigin, ExtRef, RemoteExt } from "../../bridge/extTypes";
import { plural } from "../../lib/format";

/** Las herramientas cuyas extensiones sabe gestionar copysse. */
export const EXT_TOOLS = ["claude", "codex", "agy"];

export const KIND_NAME: Record<ExtKind, string> = {
  skill: "Skill", command: "Comando", agent: "Agente", rule: "Regla", mcp: "Servidor MCP", plugin: "Plugin", marketplace: "Catálogo de plugins", hook: "Hook",
};

const ORIGIN_WHY: Record<Exclude<ExtOrigin, "user">, string> = {
  project: "es de un proyecto: bórrala en su repositorio",
  plugin: "es de un plugin",
  synced: "es de tu cuenta en la nube",
  builtin: "viene con el producto",
  managed: "es de tu organización",
};

/** De quién es, si no es tuya ("" = tuya). */
export const ORIGIN_NAME: Record<ExtOrigin, string> = {
  user: "", project: "de un proyecto", plugin: "de un plugin", synced: "de la nube", builtin: "del producto", managed: "de tu organización",
};

/** El id de una fila para marcarla y para pasarla a otra pantalla (NavTarget.exts). */
export const extId = (r: ExtRef): string => JSON.stringify([r.tool, r.account, r.scope, r.kind, r.name, r.origin, r.project]);

/** Va como archivos: puede guardarse en el servidor (un MCP o un plugin, no). */
export const isFileKind = (k: ExtKind) => k === "skill" || k === "command" || k === "agent" || k === "rule";

const isRemovableKind = (k: ExtKind) => isFileKind(k) && k !== "rule";

/** Por qué no se puede borrar ("" = se puede). */
export function whyNotRemovable(x: ExtItem): string {
  if (x.removable && isRemovableKind(x.kind)) return "";
  if (x.kind === "rule") return "son instrucciones, y en esta versión no se borran";
  if (x.origin !== "user") return ORIGIN_WHY[x.origin];
  return isRemovableKind(x.kind) ? "copysse solo la muestra" : "copysse solo borra skills, comandos y agentes";
}

/** Lo que no se puede hacer con ella y por qué, en una línea ("" si se puede todo). */
export function limitsText(x: ExtItem): string {
  const rm = whyNotRemovable(x);
  const cp = whyNotCopyable(x);
  if (cp && cp === rm) return `No se puede copiar, enviar ni borrar: ${cp}.`;
  return [cp && `No se puede copiar ni enviar: ${cp}.`, rm && `No se puede borrar: ${rm}.`].filter(Boolean).join(" ");
}

/** Por qué no se puede copiar ni enviar ("" = se puede). */
export function whyNotCopyable(x: ExtItem): string {
  if (x.copyable) return "";
  return x.origin === "user" ? "copysse solo la muestra" : ORIGIN_WHY[x.origin].split(":")[0]!;
}

/** «Ejecuta código: a, b» (solo las que lo hacen; "" si ninguna). */
export function codeText(list: { name: string; runsCode: boolean }[]): string {
  const code = list.filter((x) => x.runsCode);
  return code.length > 0 ? `${plural(code.length, "Ejecuta", "Ejecutan")} código: ${code.map((x) => x.name).join(", ")}` : "";
}

/** El estado de una del servidor. El texto de las que se separaron es largo («Distinta aquí y en el servidor…»): aquí va corto. */
export const remoteStatusText = (x: Pick<RemoteExt, "status" | "statusLabel">) => (x.status === "diverged" ? "Cambió aquí y allí" : x.statusLabel);

export interface ExtFilter {
  query: string;
  /** "" = todos. */
  kind: ExtKind | "";
  tool: string;
  favorites: boolean;
}

export const NO_FILTER: ExtFilter = { query: "", kind: "", tool: "", favorites: false };

/** Lo que se puede buscar de una, de aquí o del servidor. */
interface Searchable { kind: ExtKind; name: string; description: string; tool: string; favorite: boolean }

export function matchesExt(x: Searchable, f: ExtFilter): boolean {
  const q = f.query.trim().toLowerCase();
  return (!f.kind || x.kind === f.kind) && (!f.tool || x.tool === f.tool) && (!f.favorites || x.favorite)
    && (!q || [x.name, x.description].some((v) => v.toLowerCase().includes(q)));
}

/** Favoritas, luego lo tuyo y después lo demás; dentro, por nombre. */
export function sortExts(items: ExtItem[]): ExtItem[] {
  const rank = (x: ExtItem) => (x.favorite ? 0 : x.origin === "user" ? 1 : 2);
  return [...items].sort((a, b) => rank(a) - rank(b) || a.name.localeCompare(b.name) || a.tool.localeCompare(b.tool) || a.account.localeCompare(b.account));
}

/** Las de una misma cuenta (o del equipo): copiar, guardar y subir son de una sola cada vez. */
export interface ExtSource { key: string; tool: string; account: string; items: ExtItem[] }

export function bySource(items: ExtItem[]): ExtSource[] {
  const out = new Map<string, ExtSource>();
  for (const x of items) {
    const key = `${x.tool}/${x.account}`;
    const g = out.get(key) ?? { key, tool: x.tool, account: x.account, items: [] };
    g.items.push(x);
    out.set(key, g);
  }
  return [...out.values()];
}
