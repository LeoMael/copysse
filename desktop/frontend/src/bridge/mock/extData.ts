// Skills de ejemplo (puente simulado): de Claude (dos cuentas), Codex y Antigravity CLI (compartidas por todas sus cuentas), y las
// subidas al espacio personal. «desplegar» ejecuta código y es distinta en cada cuenta; «notas-agy» es del equipo. Nunca hay secretos.
import type { ExtItem, ExtKind, RemoteExt } from "../extTypes";
import type { SyncStatus } from "../serverTypes";
import { STATUS_LABEL } from "./serverData";

const HOMES: Record<string, string> = { "claude/personal": "/home/mael/.claude", "claude/trabajo": "/home/mael/.claude-trabajo",
  "codex/principal": "/home/mael/.codex", "agy/": "/home/mael/.gemini/antigravity" };
const DIRS: Partial<Record<ExtKind, string>> = { skill: "skills", command: "commands", agent: "agents" };

function ext(tool: string, account: string, kind: ExtKind, name: string, extra: Partial<ExtItem>): ExtItem {
  const own = (extra.origin ?? "user") === "user" && kind !== "rule";
  const home = HOMES[`${tool}/${account}`] ?? "";
  return { tool, account, scope: account ? "account" : "machine", kind, name, origin: "user", project: "", key: `${kind}:${name.toLowerCase()}`, version: "",
    description: "", path: `${home}/${DIRS[kind] ?? kind}/${name}${kind === "skill" ? "" : ".md"}`, size: 4_200, hash: name, runsCode: false, plugin: false, hasSecrets: false,
    copyable: own || kind === "rule", removable: own && DIRS[kind] !== undefined, favorite: false, warnings: [], ...extra };
}

export function initialExtItems(): ExtItem[] {
  return [
    ext("claude", "personal", "skill", "revisar-pr", { description: "Revisa un pull request y comenta los fallos reales.", size: 18_400 }),
    ext("claude", "trabajo", "skill", "revisar-pr", { description: "Revisa un pull request y comenta los fallos reales.", size: 18_400 }),
    ext("claude", "personal", "skill", "desplegar", { description: "Despliega el proyecto en el VPS con su script.", size: 52_000, hash: "desplegar-2", runsCode: true, hasSecrets: true }),
    ext("claude", "trabajo", "skill", "desplegar", { description: "Despliega el proyecto en el VPS.", size: 47_300, hash: "desplegar-1", runsCode: true }),
    ext("claude", "personal", "command", "resumen", { description: "Resume lo hecho hoy en el repositorio.", size: 900 }),
    ext("claude", "personal", "agent", "tester", { description: "Escribe y ejecuta pruebas.", size: 2_100 }),
    ext("claude", "personal", "rule", "instructions", { description: "CLAUDE.md de la cuenta", path: "/home/mael/.claude/CLAUDE.md", size: 1_700 }),
    ext("claude", "personal", "mcp", "github", { description: "Servidor MCP de GitHub", path: "/home/mael/.claude.json", runsCode: true, hasSecrets: true, size: 0 }),
    ext("claude", "personal", "skill", "pdf", { origin: "plugin", description: "Del plugin document-skills.", copyable: false, removable: false, size: 0, hash: "" }),
    ext("codex", "principal", "skill", "revisar-pr", { description: "Revisa un pull request y comenta los fallos reales.", size: 18_400 }),
    ext("codex", "principal", "skill", "migraciones", { description: "Crea migraciones de base de datos.", size: 9_800 }),
    ext("agy", "", "skill", "notas-agy", { description: "Guarda notas del proyecto. <b>no es HTML</b>", size: 3_300 }),
  ];
}

function remote(tool: string, kind: ExtKind, name: string, rev: number, status: SyncStatus, extra: Partial<RemoteExt>): RemoteExt {
  const key = `${tool}:${kind}:${name}`;
  return { space: "personal", tool, kind, name, key, ref: `${key}@${rev}`, description: "", status, statusLabel: STATUS_LABEL[status], note: "", account: "", scope: "", bytes: 18_400,
    files: 3, runsCode: false, plugin: false, withSecrets: false, rev, versions: 1, size: 6_200, storedSize: 6_200, author: "mael@fedora-pc", by: "mael@fedora-pc",
    pushedAt: "2026-11-28T10:00:00Z", favorite: false, ...extra };
}

export function initialRemoteExts(): RemoteExt[] {
  return [
    remote("claude", "skill", "revisar-pr", 12, "up_to_date", { description: "Revisa un pull request y comenta los fallos reales.", account: "personal", scope: "account", versions: 2, storedSize: 12_100 }),
    remote("claude", "skill", "desplegar", 14, "diverged", { description: "Despliega el proyecto en el VPS.", account: "personal", scope: "account", runsCode: true, files: 5, bytes: 47_300, size: 15_000, storedSize: 15_000, by: "mael@macbook", pushedAt: "2026-11-29T18:20:00Z" }),
    remote("codex", "skill", "traducir", 9, "server_only", { description: "Traduce textos manteniendo el formato.", by: "mael@macbook", author: "mael@macbook", bytes: 5_100, files: 1, size: 1_900, storedSize: 1_900 }),
  ];
}

const CONTENT: Record<string, string> = {
  "revisar-pr": "---\nname: revisar-pr\ndescription: Revisa un pull request y comenta los fallos reales.\n---\n\n# Revisar un PR\n\n1. Lee el diff entero.\n2. Comenta solo lo que falla de verdad.\n",
  desplegar: "---\nname: desplegar\n---\n\n# Desplegar\n\nEjecuta `scripts/deploy.sh` con la llave ••••••••.\n",
  "notas-agy": "# Notas\n\n<script>alert(1)</script>\n",
};

/** El SKILL.md de ejemplo de una extensión. */
export const contentOf = (name: string) => CONTENT[name] ?? `# ${name}\n\nInstrucciones de ejemplo.\n`;
