// Guiones simulados de Gestión → Conversaciones. Pistas: «Migrar el login a OAuth» está abierta y «Refactor del router» tiene
// un traspaso: ninguna se deja borrar. Las de Antigravity CLI solo se listan.
import type { ChatInfo, ChatList, ChatListReq, ChatRef, ChatTranscript, ChatTrash, LocalChat } from "../chatTypes";
import type { Line, Session } from "../types";
import { messagesOf, pageOf, textCount } from "./chatText";
import { conversationsText, countText, formatSize } from "../../lib/format";
import type { Step } from "./runner";
import type { MockState } from "./state";
import { STATUS_LABEL } from "./serverData";

const DAY = 86_400_000;
const READABLE = ["claude", "codex"];
const info = (text: string): Line => ({ kind: "info", text });
const fail = (text: string): Step[] => [{ kind: "error", lines: [{ kind: "error", text }] }];

function hubOf(st: MockState, tool: string, id: string): LocalChat["hub"] {
  const c = st.hubChats.find((x) => x.tool === tool && x.id === id && x.by !== "");
  if (!c) return null;
  const status = c.status === "local_newer" || c.status === "diverged" ? "local_newer" : "up_to_date";
  return { server: "vps", team: "", status, statusLabel: STATUS_LABEL[status] };
}

function resumeOf(st: MockState, tool: string, account: string, s: Session): string {
  if (s.running) return "";
  const cmd = st.findAccount(tool, account)?.command ?? tool;
  return `cd ${s.cwd} && ${cmd} ${tool === "codex" ? "resume" : "--resume"} ${s.id}`;
}

function localChat(st: MockState, key: string, s: Session): LocalChat {
  const [tool = "", name = ""] = key.split("/");
  const account = name || "default";
  const readable = READABLE.includes(tool);
  const handoff = st.handoffs.find((h) => h.tool === tool && h.chat === s.id);
  return { tool, account, id: s.id, title: s.title, project: s.cwd.split("/").pop() ?? "", cwd: s.cwd, lastUsed: s.modTime,
    created: readable ? new Date(Date.parse(s.modTime) - 3 * DAY).toISOString() : "", size: s.size, messages: readable ? textCount(s.id) : 0,
    state: s.running ? "open" : handoff ? "handed_off" : "idle", archived: false, approx: s.size > 1 << 20 ? ["messages"] : [],
    open: s.running ? { pid: 41_233, cwd: s.cwd, started: new Date(Date.now() - 2 * 3_600_000).toISOString() } : null,
    handoff: handoff ? { id: handoff.id, server: handoff.server } : null, hub: hubOf(st, tool, s.id), canRead: readable, canRemove: readable,
    resume: resumeOf(st, tool, account, s) };
}

const allChats = (st: MockState): LocalChat[] => Object.entries(st.sessions).flatMap(([key, list]) => list.map((s) => localChat(st, key, s)));

function matches(c: LocalChat, req: ChatListReq): boolean {
  const old = Date.now() - Date.parse(c.lastUsed) >= req.olderThanDays * DAY;
  return (!req.tool || c.tool === req.tool) && (!req.account || c.account === req.account) && (!req.project || c.cwd === req.project)
    && (!req.open || c.state === "open") && (req.olderThanDays === 0 || old);
}

const SORTS: Record<string, (a: LocalChat, b: LocalChat) => number> = {
  size: (a, b) => b.size - a.size,
  created: (a, b) => b.created.localeCompare(a.created),
};

export function chatsList(st: MockState, req: ChatListReq): ChatList {
  const chats = allChats(st).filter((c) => matches(c, req)).sort(SORTS[req.sort] ?? ((a, b) => b.lastUsed.localeCompare(a.lastUsed)));
  const processes = req.tool === "" || req.tool === "codex"
    ? [{ tool: "codex", pid: 52_110, cwd: "/home/mael/proyectos/notas", started: new Date(Date.now() - 20 * 60_000).toISOString() }] : [];
  return { chats, processes, size: chats.reduce((n, c) => n + c.size, 0), warnings: [] };
}

function find(st: MockState, ref: ChatRef): LocalChat {
  const c = allChats(st).find((x) => x.tool === ref.tool && x.account === ref.account && x.id === ref.id);
  if (!c) throw { message: `no hay ninguna conversación ${ref.id.slice(0, 8)} en este equipo` };
  return c;
}

export function chatInfo(st: MockState, ref: ChatRef): ChatInfo {
  const chat = { ...find(st, ref), approx: [] };
  const home = st.findAccount(ref.tool, ref.account)?.home ?? "";
  const log = `${home}/projects/${chat.cwd.replaceAll("/", "-")}/${chat.id}.jsonl`;
  return { chat, versions: ["2.1.38", "2.1.40"], models: ["claude-opus-5-5"], branch: "main", log, logSize: Math.round(chat.size * 0.9), badLines: 0,
    files: chat.canRead ? [{ path: log, size: Math.round(chat.size * 0.9), dir: false }, { path: `${home}/file-history/${chat.id}`, size: Math.round(chat.size * 0.1), dir: true }] : [],
    skipped: [], warnings: [] };
}

export function chatShow(st: MockState, ref: ChatRef, from: number, limit: number): ChatTranscript {
  const chat = find(st, ref);
  if (!chat.canRead) throw { message: "leer el chat no está disponible para Antigravity CLI" };
  return { chat, page: pageOf(messagesOf(chat.id, chat.lastUsed), from, limit), warnings: [] };
}

/** Por qué no se mueve ("" = se puede), como lo dice el motor con las pistas de la app. */
function refused(c: LocalChat): string {
  if (!c.canRemove) return "borrar conversaciones no está disponible para Antigravity CLI";
  if (c.handoff) return `la conversación ${c.id.slice(0, 8)} tiene un traspaso en ${c.handoff.server}: no se borra hasta cerrarlo. Ve a Servidor → Sesiones.`;
  if (c.state === "open") return `la conversación está abierta (${c.id.slice(0, 8)}): ciérrala y vuelve a intentarlo`;
  return "";
}

const keyOf = (st: MockState, c: LocalChat) => Object.keys(st.sessions).find((k) => k === `${c.tool}/${c.account}` || k === `${c.tool}/`) ?? "";

function toTrash(st: MockState, chats: LocalChat[]): void {
  for (const c of chats) {
    const key = keyOf(st, c);
    const session = st.sessions[key]!.find((s) => s.id === c.id)!;
    st.sessions[key] = st.sessions[key]!.filter((s) => s !== session);
    st.manage.chatTrash.unshift({ key, session, entry: { id: st.manage.trashId("t"), tool: c.tool, account: c.account, chat: c.id, title: c.title,
      project: c.project, cwd: c.cwd, lastUsed: c.lastUsed, trashedAt: new Date().toISOString(), expiresAt: new Date(Date.now() + 30 * DAY).toISOString(), size: c.size, problem: "" } });
  }
}

function trashSteps(st: MockState, chats: LocalChat[], kept: { chat: LocalChat; why: string }[]): Step[] {
  const size = chats.reduce((n, c) => n + c.size, 0);
  const keptLines = kept.map((k) => info(`  (se queda) «${k.chat.title}»: ${k.why}`));
  if (chats.length === 0) return [{ kind: "review", lines: [...keptLines, info("No hay nada que mover a la papelera.")] }, { kind: "done", lines: [info("No se movió nada.")] }];
  const only = chats.filter((c) => !c.hub).length;
  return [
    { kind: "review", lines: [info("A la papelera de copysse:"), ...chats.map((c) => info(`  • ${c.tool} ${c.id.slice(0, 8)}  «${c.title}»  ${formatSize(c.size)}`)), ...keptLines,
      info("La memoria del proyecto no se toca. El espacio se libera al vaciar la papelera; pasados 30 días se borra al borrar otras o al abrir la app."),
      ...(only ? [{ kind: "warn" as const, text: `! de ${conversationsText(only)} no se sabe que haya otra copia: al vaciar la papelera se pierde para siempre` }] : [])] },
    { kind: "confirm", id: "session_rm", danger: false,
      question: info(`Se mueve a la papelera de copysse ${conversationsText(chats.length)} (${formatSize(size)}), y se puede restaurar durante 30 días. ¿Seguir?`) },
    { kind: "effect", run: () => toTrash(st, chats) },
    { kind: "done", lines: chats.map((c) => ({ kind: "ok", text: `✓ En la papelera: «${c.title}»` })) },
  ];
}

export function chatsRemoveSteps(st: MockState, refs: ChatRef[]): Step[] {
  if (refs.length === 0) throw { message: "elige al menos una conversación" };
  const chats = refs.map((r) => find(st, r));
  const no = chats.map(refused).find(Boolean);
  return no ? fail(no) : trashSteps(st, chats, []);
}

export function chatsPruneSteps(st: MockState, req: ChatListReq): Step[] {
  if (req.olderThanDays <= 0) throw { message: "di desde hace cuántos días no se usan" };
  const list = chatsList(st, req).chats;
  return trashSteps(st, list.filter((c) => !refused(c)), list.filter((c) => refused(c)).map((chat) => ({ chat, why: refused(chat) })));
}

export function chatTrash(st: MockState): ChatTrash {
  const entries = st.manage.chatTrash.map((t) => t.entry);
  return { entries, size: entries.reduce((n, e) => n + e.size, 0), expired: 0, broken: 0, warnings: [] };
}

export function trashRestoreSteps(st: MockState, ids: string[]): Step[] {
  const found = st.manage.chatTrash.filter((t) => ids.includes(t.entry.id));
  if (found.length === 0) return fail("no está en la papelera");
  return [{ kind: "effect", run: () => {
    for (const t of found) st.addSessions(t.key, [t.session]);
    st.manage.chatTrash = st.manage.chatTrash.filter((t) => !found.includes(t));
  } }, { kind: "done", lines: found.map((t) => ({ kind: "ok", text: `✓ Restaurada «${t.entry.title}» (${t.entry.tool}, cuenta ${t.entry.account})` })) }];
}

export function trashEmptySteps(st: MockState, olderThanDays: number): Step[] {
  const found = st.manage.chatTrash.filter((t) => olderThanDays === 0 || Date.now() - Date.parse(t.entry.trashedAt) >= olderThanDays * DAY);
  const size = found.reduce((n, t) => n + t.entry.size, 0);
  if (found.length === 0) return [{ kind: "review", lines: [info("No hay nada que borrar en la papelera.")] }, { kind: "done", lines: [info("La papelera ya estaba vacía.")] }];
  return [
    { kind: "review", lines: [{ kind: "danger", text: "Se borrarán para siempre:" }, ...found.map((t) => info(`  ${t.entry.tool} «${t.entry.title}»  ${formatSize(t.entry.size)}`))] },
    { kind: "confirm", id: "trash_empty", danger: true, trash: { titles: found.map((t) => t.entry.title), size },
      question: { kind: "danger", text: `Se borra para siempre ${conversationsText(found.length)} de la papelera (${formatSize(size)}). No se puede deshacer. ¿Borrar?` } },
    { kind: "effect", run: () => { st.manage.chatTrash = st.manage.chatTrash.filter((t) => !found.includes(t)); } },
    { kind: "done", lines: [{ kind: "ok", text: `✓ Papelera: se borró ${countText(found.length, "conversación", "conversaciones")} (${formatSize(size)}).` }] },
  ];
}
