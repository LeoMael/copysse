// Guiones simulados de Servidor → Sesiones y Estado, borrar una entrega, ver un chat guardado y el nombre de este equipo. Pistas: el
// traspaso de «otro-portatil» solo se para con la confirmación de peligro; «Copias de seguridad» está abierta sin copysse.
import type {
  AttachCommand, CopysseThere, RemoteHandoff, ServerChatReq, ServerChatTranscript, ServerSessions, ServerStatus, ServerStopInfo,
} from "../sessionTypes";
import type { Line } from "../types";
import type { HandoffEntry } from "../handoffTypes";
import { chatVersions } from "./contentOps";
import { messagesOf, pageOf } from "./chatText";
import { attachFor } from "./handoffData";
import type { Step } from "./runner";
import type { MockState } from "./state";

const info = (text: string): Line => ({ kind: "info", text });
const failed = (text: string): Step[] => [{ kind: "error", lines: [{ kind: "error", text }] }];
const HERE = "1.4.0";
const OTHER_ID = "h-20261128-1005-77aa";

export function copysseThere(st: MockState): CopysseThere {
  if (st.manage.sessionsMissing === "no_copysse") return { path: "", version: "", here: HERE, state: "missing", needsUpdate: true, warning: "copysse no está en el servidor" };
  const path = "/home/copysse/.local/bin/copysse";
  if (st.copysse === "ok") return { path, version: HERE, here: HERE, state: "current", needsUpdate: false, warning: "" };
  return { path, version: "1.3.0", here: HERE, state: "outdated", needsUpdate: true, warning: `el copysse del servidor es más antiguo que el de aquí (allí 1.3.0; aquí ${HERE})` };
}

function ofEntry(h: HandoffEntry): RemoteHandoff {
  return { id: h.id, tool: h.tool, chat: h.chat, account: "default", work: h.project, project: h.project, title: h.title, state: h.state === "running" ? "running" : h.state === "stopped" ? "stopped" : "missing",
    changes: h.changes, startedAt: h.startedAt, lastActivity: h.lastActivity, here: true, from: "mael@fedora-pc", attach: h.attach, attachArgv: h.attachArgv, error: h.error,
    kept: h.kept, returned: h.returned, unreadable: false };
}

/** El que pasó otro equipo: se ve y se para, pero solo se trae desde él. */
function otherHandoff(): RemoteHandoff {
  return { id: OTHER_ID, tool: "claude", chat: "6a7b8c9d-0000-4000-8000-00000000cc01", account: "default", work: "tienda", project: "", title: "", state: "running", changes: 3,
    startedAt: new Date(Date.now() - 5 * 3_600_000).toISOString(), lastActivity: new Date(Date.now() - 60_000).toISOString(), here: false, from: "mael@otro-portatil",
    ...attachFor("copysse-claude-tienda-77aa01"), error: "", kept: false, returned: false, unreadable: false };
}

function handoffsOf(st: MockState, server: string): RemoteHandoff[] {
  const mine = st.handoffs.filter((h) => h.server === server).map(ofEntry);
  return st.manage.sessionsMissing || st.stoppedOther ? mine : [...mine, otherHandoff()];
}

export function serverSessions(st: MockState, name: string, all: boolean): ServerSessions {
  const srv = st.server(name);
  const missing = st.manage.sessionsMissing;
  const sessions = missing ? [] : st.manage.remoteChats.filter((c) => all || c.open);
  return { server: srv.name, target: srv.target, copysse: copysseThere(st), missing, handoffs: handoffsOf(st, srv.name), sessions, processes: missing ? [] : st.manage.remoteProcs,
    truncated: false, handoffsError: "", sessionsError: missing === "old_copysse" ? "el copysse del servidor es antiguo para esto" : "" };
}

export function sessionAttach(st: MockState, name: string, id: string): AttachCommand {
  const h = handoffsOf(st, st.server(name).name).find((x) => x.id === id);
  if (!h) throw { message: `no hay ninguna sesión ${id} en el servidor` };
  return { command: h.attach, argv: h.attachArgv };
}

function stopAsk(server: string, stop: ServerStopInfo): Step {
  if (stop.here) return { kind: "confirm", id: "handoff_stop", danger: false, stop, question: info(`¿Cerrar el agente del traspaso ${stop.handoff} en ${server}? Se cierra cuando termine su respuesta; su trabajo sigue allí hasta que lo traigas.`) };
  const text = stop.handoff
    ? `El traspaso ${stop.handoff} lo pasó otro equipo (${stop.from}) y su agente está trabajando en ${server}. Se cerrará cuando termine su respuesta; su trabajo sigue allí, pero solo se puede traer desde ese equipo. ¿Cerrarlo?`
    : `${stop.tool} está abierto en ${server} y no lo arrancó copysse (pid ${stop.pid}). Se le pedirá que termine: lo que esté haciendo se corta y puede perder lo que no haya guardado. ¿Pararlo?`;
  return { kind: "confirm", id: "server_stop", danger: true, stop, question: { kind: "danger", text } };
}

/** Lo que nombra id y qué cambia al pararlo. */
function stopTarget(st: MockState, server: string, id: string): { stop: ServerStopInfo; run: () => void } | null {
  const h = handoffsOf(st, server).find((x) => x.id === id);
  if (h) {
    const run = () => { if (h.here) st.handoffs = st.handoffs.map((e) => (e.id === id ? { ...e, state: "stopped", stateLabel: "el agente terminó (código 0)" } : e)); else st.stoppedOther = true; };
    return { stop: { handoff: h.id, from: h.from, here: h.here, tool: h.tool, title: h.title, pid: 0, started: h.startedAt, cwd: "" }, run };
  }
  const m = st.manage;
  const chat = m.remoteChats.find((c) => c.open && (c.ref === id || c.open.ref === id));
  const proc = chat?.open ?? m.remoteProcs.find((p) => p.ref === id);
  if (!proc) return null;
  const run = () => { m.remoteChats = m.remoteChats.map((c) => (c === chat ? { ...c, open: null, state: "idle" } : c)); m.remoteProcs = m.remoteProcs.filter((p) => p !== proc); };
  return { stop: { handoff: "", from: "", here: false, tool: proc.tool, title: chat?.title ?? "", pid: proc.pid, started: proc.started, cwd: proc.cwd }, run };
}

export function sessionStopSteps(st: MockState, name: string, id: string): Step[] {
  const srv = st.server(name);
  const t = stopTarget(st, srv.name, id);
  if (!t) return failed("ese proceso ya no es el que se vio");
  return [{ kind: "review", lines: [info(`Servidor ${srv.name} (${srv.target}), se va a parar:`), info(`  ${t.stop.tool} ${t.stop.title || t.stop.cwd || t.stop.handoff}`)] },
    stopAsk(srv.name, t.stop), { kind: "effect", run: t.run }, { kind: "done", lines: [{ kind: "ok", text: `✓ Parado en ${srv.name}.` }] }];
}

export function sessionRemoveSteps(st: MockState, name: string, id: string): Step[] {
  const srv = st.server(name);
  const c = st.manage.remoteChats.find((x) => x.ref === id || x.id === id);
  if (!c) return failed(`no hay ninguna sesión ${id} en el servidor`);
  if (c.open) return failed(`la conversación está abierta en ${srv.name}: ciérrala antes de borrarla`);
  return [{ kind: "review", lines: [info(`Servidor ${srv.name} (${srv.target}), a su papelera:`), info(`  «${c.title}»`)] },
    { kind: "confirm", id: "server_session_rm", danger: false, question: info(`¿Mandar «${c.title}» a la papelera de ${srv.name}? Se puede recuperar allí durante 30 días.`) },
    { kind: "effect", run: () => { st.manage.remoteChats = st.manage.remoteChats.filter((x) => x !== c); } },
    { kind: "done", lines: [{ kind: "ok", text: `✓ «${c.title}» está en la papelera de ${srv.name}.` }] }];
}

export function serverStatus(st: MockState, name: string): ServerStatus {
  const srv = st.server(name);
  const user = st.serverUsers[srv.name] ?? "dedicated";
  const checks = st.serverChecks[srv.name] ?? [];
  return { server: srv.name, target: srv.target, user: srv.target.slice(0, srv.target.lastIndexOf("@")), dedicated: user === "dedicated", canRoot: user === "sudo",
    copysse: copysseThere(st), claude: "2.1.40 (Claude Code)", codex: "codex-cli 0.98.0", tmux: "tmux 3.4", git: "git version 2.43.0", free: 18_240 * 1_048_576,
    ok: !checks.some((c) => c.level === "error"), checks };
}

export function deliveryRemoveSteps(st: MockState, name: string, id: string): Step[] {
  const srv = st.server(name);
  const d = st.deliveries.find((x) => x.id === id);
  if (!d) return failed(`no hay ninguna entrega de cuenta ${id} en ${srv.name}`);
  return [{ kind: "confirm", id: "server_account_rm", danger: false, question: info(`¿Borrar de ${srv.name} la entrega ${d.id} (${d.tool}, cuenta ${d.account})? La cuenta de cada equipo no se toca.`) },
    { kind: "effect", run: () => { st.deliveries = st.deliveries.filter((x) => x !== d); } }, { kind: "done", lines: [{ kind: "ok", text: `✓ Entrega ${d.id} borrada de ${srv.name}.` }] }];
}

export function serverChatShow(st: MockState, req: ServerChatReq): ServerChatTranscript {
  const { chat, versions } = chatVersions(st, req);
  const version = req.rev ? versions.find((v) => v.n === req.rev) : versions[0];
  if (!version) throw { message: "esa versión ya no se guarda" };
  if (chat.tool === "agy") throw { message: "leer el chat no está disponible para Antigravity CLI" };
  return { chat, version, page: pageOf(messagesOf(chat.id, version.pushedAt), req.from, req.limit) };
}

export function deviceRenameSteps(st: MockState, name: string): Step[] {
  const d = st.manage.device;
  if (!/^[\p{L}\p{N}]([\p{L}\p{N} ._-]{0,62}[\p{L}\p{N}._-])?$/u.test(name)) throw { message: `nombre de equipo no válido "${name}": de 1 a 64 letras, dígitos, espacios, '.', '_' o '-'` };
  const rename = () => { st.manage.device = { ...d, name, aliases: [...d.aliases.filter((a) => a !== name), d.name] }; };
  return [{ kind: "effect", run: rename }, { kind: "done", lines: [{ kind: "ok", text: `✓ Este equipo pasa a llamarse «${name}» (antes «${d.name}»).` }] }];
}
