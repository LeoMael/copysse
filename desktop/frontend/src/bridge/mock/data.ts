// Datos de ejemplo del puente simulado (solo para `npm run dev:mock` y los tests).
import type { Account, Caps, Line, ProvisionItems, Session, Tool } from "../types";

const ALL: Caps = { sessions: true, export: true, import: true, auth: true, accounts: true, credentials: true, login: true, liveCheck: true, hub: true,
  handoff: true };
const SESSIONS_ONLY: Caps = { ...ALL, auth: false, accounts: false, credentials: false, login: false, liveCheck: false, hub: false, handoff: false };

export function initialTools(): Tool[] {
  return [
    { id: "claude", name: "Claude Code", version: "2.1.40", detected: true, experimental: false, caps: ALL, authModes: ["creds", "token"] },
    { id: "codex", name: "Codex", version: "0.98.0", detected: true, experimental: false, caps: { ...ALL, credentials: false, login: false, liveCheck: false }, authModes: ["creds"] },
    { id: "opencode", name: "OpenCode", version: "", detected: false, experimental: false, caps: SESSIONS_ONLY, authModes: ["creds"] },
    { id: "agy", name: "Antigravity CLI", version: "1.5.16", detected: true, experimental: true, caps: { ...SESSIONS_ONLY, accounts: true, login: true, hub: true }, authModes: [] },
  ];
}

function account(tool: string, name: string, extra: Partial<Account>): Account {
  return { tool, name, command: tool, email: "", emailSource: "", home: "", auth: "sin sesión", loggedIn: false, formatOnly: false, sessionClosed: false, sessions: 0, main: false, active: false, ...extra };
}

export function initialAccounts(): Account[] {
  return [
    account("agy", "default", { main: true, active: true, home: "/home/mael/.gemini" }),
    account("agy", "2", { command: "agy2", home: "/home/mael/.gemini-copysse-2" }),
    account("claude", "personal", { email: "mael@example.com", emailSource: "status", home: "/home/mael/.claude", auth: "OAuth (Pro)", loggedIn: true, main: true, active: true }),
    account("claude", "trabajo", { command: "claude-trabajo", email: "mael@empresa.example", emailSource: "stored", home: "/home/mael/.claude-trabajo", auth: "token", loggedIn: true, formatOnly: true }),
    // El mismo correo que la principal: solo el comando las distingue.
    account("claude", "clientes", { command: "claude-clientes", email: "mael@example.com", emailSource: "status", home: "/home/mael/.claude-clientes", auth: "OAuth (Max)", loggedIn: true }),
    account("codex", "principal", { email: "mael@example.com", emailSource: "status", home: "/home/mael/.codex", auth: "ChatGPT", loggedIn: true, main: true, active: true }),
    // Sesión copiada que el otro equipo renovó: aquí se cerró (Gestión → Cuentas ofrece volver a copiarla).
    account("codex", "trabajo", { command: "codex-trabajo", email: "mael@empresa.example", emailSource: "remembered", home: "/home/mael/.codex-trabajo", auth: "sesión cerrada", sessionClosed: true }),
  ];
}

function session(id: string, title: string, cwd: string, size: number, modTime: string, running = false): Session {
  return { id, title, cwd, size, modTime, running };
}

const API = "/home/mael/proyectos/api";
const WEB = "/home/mael/proyectos/web";

/** Sesiones por "herramienta/cuenta" ("" = cuenta principal). */
export function initialSessions(): Record<string, Session[]> {
  return {
    "claude/personal": [
      session("7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6", "Migrar el login a OAuth", API, 2_450_000, "2026-11-14T09:12:00Z", true),
      session("1a2b3c4d-0000-4000-8000-000000000002", "Arreglar tests de pagos", API, 830_000, "2026-11-13T17:40:00Z"),
      session("1a2b3c4d-0000-4000-8000-000000000003", "Refactor del router <b>no es HTML</b>", WEB, 1_200_000, "2026-11-12T11:05:00Z"),
      session("1a2b3c4d-0000-4000-8000-000000000004", "Modo oscuro y variables CSS", WEB, 96_000, "2026-11-10T08:30:00Z"),
    ],
    "claude/trabajo": [
      session("2b3c4d5e-0000-4000-8000-000000000001", "Informe trimestral", "/home/mael/empresa/informes", 410_000, "2026-11-11T15:00:00Z"),
    ],
    "codex/principal": [
      session("019a1b2c-3d4e-7f00-8000-000000000001", "Script de despliegue", API, 150_000, "2026-11-09T10:00:00Z"),
      session("019a1b2c-3d4e-7f00-8000-000000000002", "Limpiar dependencias", WEB, 72_000, "2026-11-08T19:20:00Z"),
    ],
    "agy/": [session("agy-0001", "Prototipo de agente", API, 33_000, "2026-11-07T12:00:00Z")],
  };
}

export const SESSION_WARNINGS: Record<string, Line[]> = {
  "claude/personal": [{ kind: "warn", text: "1 sesión con formato desconocido se omitió." }],
};

export const PROVISION: Record<string, ProvisionItems> = {
  claude: {
    all: ["settings.json", "CLAUDE.md", "agents", "commands", "hooks", "plugins", "mcp"],
    defaults: ["settings.json", "CLAUDE.md", "agents", "commands"],
  },
  codex: { all: ["config.toml", "AGENTS.md", "prompts"], defaults: ["config.toml", "AGENTS.md"] },
};

export const DOCTOR_LINES: Line[] = [
  { kind: "ok", text: "copysse 1.4.0 (linux/amd64)" },
  { kind: "ok", text: "claude 2.1.40 detectado en /home/mael/.local/bin/claude" },
  { kind: "ok", text: "codex 0.98.0 detectado en /usr/local/bin/codex" },
  { kind: "warn", text: "opencode no está instalado: no se puede importar a esta herramienta." },
  { kind: "danger", text: "agy es experimental: el formato de sus sesiones puede cambiar." },
  { kind: "info", text: "Llavero del sistema: Secret Service (GNOME Keyring)" },
];

export const PICKS = {
  file: "/home/mael/Descargas/sesiones-claude-2026-11-12.copysse",
  authFile: "/home/mael/Descargas/claude-personal-token-2026-11-12.copysse-auth",
  /** La llave pública ssh de otro miembro (Servidor → Grupos → Añadir miembro). */
  pubKey: "/home/mael/Descargas/ana_ed25519.pub",
  /** La llave ssh privada de este equipo (Servidor → Estado → Añadir servidor → Usar un usuario que ya tengo). */
  sshKey: "/home/mael/.ssh/vps_ed25519",
  dir: "/home/mael/proyectos/api",
  saveDir: "/home/mael/Descargas",
};
