// Datos de ejemplo de «Pasar el trabajo al servidor» (puente simulado): un traspaso de «web» en marcha en el VPS y lo que
// dice la comprobación previa. El copysse del servidor es antiguo (1.3.0) hasta que se sube el de la app. Nunca hay secretos.
import type { HandoffEntry, HandoffMemory, HandoffPlan } from "../handoffTypes";
import type { Check, Line } from "../types";

export const WEB_ROOT = "/home/mael/proyectos/web";
/** Las carpetas que son repositorios git (las demás solo se pueden llevar enteras). */
export const GIT_ROOTS = ["/home/mael/proyectos/api", WEB_ROOT];
/** Los ignorados con secretos que no viajan sin elegirlos («Archivos extra»), por proyecto. */
export const IGNORED: Record<string, string[]> = { "/home/mael/proyectos/api": [".env", ".env.local"], [WEB_ROOT]: [".env"] };
/** Al volver, los archivos que cambiaron en los dos lados (en «web», el trabajo en marcha). */
export const BACK_CONFLICTS: Record<string, string[]> = { [WEB_ROOT]: ["src/router.ts", "package-lock.json"] };
/** Al volver, lo que el servidor trae y no se escribe aquí (ignorado aquí, con secretos o enlaces): solo queda en la rama de vuelta. */
export const BACK_HELD: Record<string, string[]> = { [WEB_ROOT]: ["node_modules/.bin/jest", ".npmrc"] };

const MIN = 60_000;
const iso = (ms: number) => new Date(ms).toISOString().replace(/\.\d{3}Z$/, "Z");
/** Con el mismo endurecimiento que el resto de ssh: sin reenviar tu agente ssh ni nada más al servidor. */
const ATTACH = ["ssh", "-a", "-x", "-o", "ClearAllForwardings=yes", "-o", "ForwardAgent=no", "-o", "ForwardX11=no", "-t",
  "-o", "ControlMaster=no", "-o", "ControlPath=none", "--", "copysse@vps.example.com", "tmux", "-L", "copysse", "attach", "-t"];

/** La orden para ver el agente de una sesión tmux, como argv y lista para copiar. */
export function attachFor(tmux: string): { attach: string; attachArgv: string[] } {
  const argv = [...ATTACH, tmux];
  return { attach: argv.join(" "), attachArgv: argv };
}

export const tmuxName = (tool: string, project: string) => `copysse-${tool}-${project}-4be2a1`;

export const MOVIL_ROOT = "/home/mael/proyectos/movil";

/** Al volver, lo nuevo que trae la memoria del proyecto (en «movil», el agente apuntó algo allí): se pregunta aparte. */
export const BACK_MEMORY: Record<string, HandoffMemory> = {
  [MOVIL_ROOT]: { dir: "/home/mael/.claude/projects/-home-mael-proyectos-movil/memory", lines: 2, files: ["notificaciones.md"] },
};

/**
 * Lo que sigue en el servidor: «Refactor del router» (web), en marcha desde hace 2 h con 5 archivos cambiados (al volver
 * trae conflictos), y «Notificaciones push» (movil, de Codex), que ya terminó y vuelve limpio.
 */
export function initialHandoffs(now = Date.now()): HandoffEntry[] {
  return [{
    id: "h-20261126-0830-9f2e", server: "vps", project: "web", root: WEB_ROOT, tool: "claude", chat: "1a2b3c4d-0000-4000-8000-000000000003",
    title: "Refactor del router", state: "running", stateLabel: "en marcha desde hace 2 h · 5 archivos cambiados", exitCode: -1,
    startedAt: iso(now - 120 * MIN), lastActivity: iso(now - 3 * MIN), changes: 5, chatSize: 1_480_000, auth: "token", snapshot: "git",
    ...attachFor(tmuxName("claude", "web")), returned: false, kept: false, error: "",
  }, {
    id: "h-20261125-1810-41c7", server: "vps", project: "movil", root: MOVIL_ROOT, tool: "codex", chat: "019a1b2c-3d4e-7f00-8000-000000000009",
    title: "Notificaciones push", state: "stopped", stateLabel: "el agente terminó (código 0) · 2 archivos cambiados", exitCode: 0,
    startedAt: iso(now - 20 * 60 * MIN), lastActivity: iso(now - 14 * 60 * MIN), changes: 2, chatSize: 380_000, auth: "none", snapshot: "git",
    ...attachFor(tmuxName("codex", "movil")), returned: false, kept: false, error: "",
  }];
}

function check(id: string, level: Check["level"], title: string, detail = "", fixId = "", fixLabel = ""): Check {
  return { id: `srv-${id}`, tool: "", account: "", level, title, detail, fixId, fixLabel };
}

export type CopysseState = "old" | "ok";
/** El dedicado, uno normal, uno normal que puede hacerse root o uno que no se pudo comprobar (cuenta como normal). */
export type ServerUser = "dedicated" | "shared" | "sudo" | "unknown";

export function copysseCheck(state: CopysseState): Check {
  return state === "ok" ? check("copysse-2", "ok", "copysse en el servidor: 1.4.0")
    : check("copysse-2", "error", "copysse del servidor es antiguo (1.3.0; aquí 1.4.0)",
      "Pulsa «Subir copysse» para llevar el de este equipo (si el servidor es del mismo sistema).", "install-copysse", "Subir copysse");
}

interface CheckInput {
  copysse: CopysseState;
  git: boolean;
  tool: string;
  /** Ignorados que no se llevan. */
  left: string[];
  /** Ya hay un traspaso de este proyecto: fallo, o aviso de peligro si se reemplaza. */
  busy: "" | "fail" | "replace";
  work: string;
  /** usuario@equipo y si puede hacerse root (aviso de peligro). */
  target: string;
  sudo: boolean;
}

export const userOf = (target: string) => target.slice(0, target.lastIndexOf("@"));

/** El aviso de un usuario que no es dedicado, como lo dice el motor. */
export function sharedWarning(target: string): Line {
  return { kind: "warn", text: `! El agente podrá leer todo lo de este usuario (llaves, otros proyectos): ${userOf(target)} no consta en el servidor como usuario dedicado de copysse. Para pasar el trabajo se recomienda uno dedicado, que no tiene nada más` };
}

/** Lo que dice la comprobación previa (§5.4), con las pistas de la app. */
export function handoffChecks(c: CheckInput): Check[] {
  const out = [check("ssh-0", "ok", `ssh conecta con ${c.target}`), check("os-1", "ok", "sistema Linux x86_64"), copysseCheck(c.copysse),
    check("tmux-3", "ok", "tmux 3.4")];
  if (c.git) out.push(check("git-4", "ok", "git version 2.43.0"), check("git.local-5", "ok", "git aquí: git version 2.47.1"));
  out.push(check("agent-6", "ok", `${c.tool} en el servidor: ${c.tool === "codex" ? "codex-cli 0.98.0" : "2.1.40 (Claude Code)"}`),
    check("account-7", "ok", "la cuenta default del servidor tiene sesión"), check("space-8", "ok", "18240 MiB libres en el servidor"),
    check("runtime.node-9", "warn", "node 20 allí, 22 aquí"));
  if (c.sudo) out.push(check("sudo-9", "error", `PELIGRO: el usuario ${userOf(c.target)} puede hacerse root con sudo o doas; un agente que corra en el servidor podría usarlo`, "usa un usuario dedicado sin sudo"));
  if (c.left.length) out.push(check("ignored-10", "warn", `no se llevan: ${c.left.join(", ")}`, "Si el agente los necesita, añádelos en «Archivos extra»."));
  const busy = `ya hay un traspaso de este proyecto en el servidor (sesión ${c.work} o carpeta ~/copysse-work/${c.work})`;
  if (c.busy === "fail") out.push(check("busy-11", "error", busy, "Tráelo de vuelta (Inicio → En el servidor) o marca «Reemplazar el trabajo que hay allí»."));
  if (c.busy === "replace") out.push(check("busy-11", "error", `${busy}: se reemplazará`));
  return out;
}

/** La vista previa con algún fallo: solo las comprobaciones. */
export function failedPlan(checks: Check[], busy: boolean, ignored: string[]): HandoffPlan {
  return { ready: false, busy, needsCopysse: checks.some((c) => c.fixId === "install-copysse"), checks, ignored, project: "", root: "", tool: "", chat: "",
    title: "", snapshot: "", history: false, sharedUser: false, changes: 0, files: [], auth: "", remoteAccount: "", workDir: "", lines: [], warnings: [] };
}
