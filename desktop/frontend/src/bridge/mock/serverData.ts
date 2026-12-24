// Datos de ejemplo del servidor propio (puente simulado): un VPS ya preparado con el usuario dedicado,
// conversaciones en los seis estados y una entrega de cuenta pendiente. Nunca hay secretos.
import type { Delivery, HubChat, Server, SyncStatus } from "../serverTypes";
import type { Check } from "../types";

export const MOCK_SERVER: Server = { name: "vps", target: "copysse@vps.example.com", port: 0, identity: "", hubDir: "~/.copysse-hub",
  default: true, lastUsed: true, connection: "connected", resolved: { user: "copysse", host: "vps.example.com", port: 22 }, spaces: ["personal"], team: "" };

export const STATUS_LABEL: Record<SyncStatus, string> = {
  up_to_date: "Al día",
  local_only: "Solo aquí",
  server_only: "Solo en el servidor",
  local_newer: "Más nueva aquí",
  server_newer: "Más nueva en el servidor",
  diverged: "Se separaron: se guardará como copia aparte",
  unknown: "No se pudo comparar con este equipo",
};

/** Como present.StatusLabel: el estado en palabras del usuario. */
export function withStatus(c: HubChat, status: SyncStatus): HubChat {
  return { ...c, status, statusLabel: STATUS_LABEL[status] };
}

export function chat(tool: string, id: string, title: string, project: string, status: SyncStatus, size: number, by: string): HubChat {
  return withStatus({ tool, id, title, project, status, statusLabel: "", size, by }, status);
}

/** Conversaciones del espacio personal y de este equipo (las de Claude Code son de la cuenta «personal»). */
export function initialHubChats(): HubChat[] {
  return [
    chat("claude", "7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6", "Migrar el login a OAuth", "api", "local_newer", 2_450_000, "mael@fedora-pc"),
    chat("claude", "5d6e7f80-0000-4000-8000-00000000aa01", "Revisar el despliegue en producción", "api", "server_only", 640_000, "mael@macbook"),
    chat("claude", "1a2b3c4d-0000-4000-8000-000000000003", "Refactor del router", "web", "diverged", 1_200_000, "mael@macbook"),
    chat("claude", "1a2b3c4d-0000-4000-8000-000000000002", "Arreglar tests de pagos", "api", "up_to_date", 830_000, "mael@fedora-pc"),
    chat("claude", "1a2b3c4d-0000-4000-8000-000000000004", "Modo oscuro y variables CSS", "", "local_only", 96_000, ""),
    chat("codex", "019a1b2c-3d4e-7f00-8000-000000000001", "Script de despliegue", "api", "server_newer", 150_000, "mael@macbook"),
    chat("agy", "agy-0002", "Prototipo de agente en el portátil", "api", "server_only", 41_000, "mael@macbook"),
  ];
}

const HOUR = 3_600_000;
const iso = (ms: number) => new Date(ms).toISOString().replace(/\.\d{3}Z$/, "Z");

/** Una entrega pendiente (subida hace 2 h desde el portátil) y una ya usada. Fechas relativas a ahora. */
export function initialDeliveries(now = Date.now()): Delivery[] {
  return [
    { id: "d-3f9a2c1b", space: "personal", tool: "claude", account: "default", mode: "token", from: "mael@macbook", createdAt: iso(now - 2 * HOUR),
      expiresAt: iso(now + 22 * HOUR), keep: false, state: "pending", usedBy: "" },
    { id: "d-91be04aa", space: "personal", tool: "codex", account: "default", mode: "creds", from: "mael@fedora-pc", createdAt: iso(now - 120 * HOUR),
      expiresAt: iso(now - 96 * HOUR), keep: false, state: "consumed", usedBy: "mael@macbook" },
  ];
}

function check(id: string, level: Check["level"], title: string, detail = "", fixId = ""): Check {
  return { id, tool: "", account: "", level, title, detail, fixId, fixLabel: fixId ? "Corregir permisos" : "" };
}

/** Lo que dice `server check` de un servidor recién preparado: los permisos se abrieron y falta copysse allí. */
export function initialServerChecks(target = MOCK_SERVER.target): Check[] {
  return [
    check("srv-ssh-0", "ok", `ssh conecta con ${target}`),
    check("srv-os-1", "ok", "sistema Linux x86_64"),
    check("srv-tools-2", "ok", "órdenes básicas del almacén disponibles"),
    check("srv-space-3", "ok", "18240 MiB libres en el servidor"),
    check("srv-sudo-4", "ok", `el usuario ${target.slice(0, target.lastIndexOf("@"))} no tiene sudo`),
    check("srv-perms-5", "warn", "~/.copysse-hub tiene permisos abiertos (drwxr-x---; 3 archivos)", "chmod -R go-rwx ~/.copysse-hub", "fix-perms"),
    check("srv-tmux-6", "ok", "tmux 3.4"),
    check("srv-git-7", "ok", "git version 2.43.0"),
    check("srv-copysse-8", "warn", "copysse del servidor es antiguo (1.3.0; aquí 1.4.0)", "solo hace falta para pasar el trabajo al servidor"),
    check("srv-agent.claude-9", "ok", "2.1.40 (Claude Code)"),
    check("srv-agent.codex-10", "ok", "codex-cli 0.98.0"),
  ];
}
