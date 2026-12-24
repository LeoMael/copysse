// Guiones simulados de lo que hay en tu servidor: lo que trabaja allí, lo guardado en cada espacio, sus versiones y borrarlo del
// servidor. Pistas: «diseno» no se puede leer (aún no te has unido); «Refactor del router» tiene un traspaso y no se deja
// borrar; en un grupo, solo se borra lo que subió este equipo.
import type { ChatRemoveReq, ChatVersions, ServerContent, ServerSkills, StoredChat, StoredChatRef, StoredSpace } from "../contentTypes";
import type { HubChat, Server } from "../serverTypes";
import type { Line } from "../types";
import { chatLine, count, info, spaceHead } from "./hubShared";
import type { Step } from "./runner";
import { withStatus } from "./serverData";
import type { MockState } from "./state";
import { ME } from "./teamData";

const HOUR = 3_600_000;
const iso = (ms: number) => new Date(ms).toISOString().replace(/\.\d{3}Z$/, "Z");
const MISSING_HERE = ["server_only", "unknown"];

/** Lo que de verdad está en el servidor (no lo que solo está aquí), con cuántas versiones se guardan. */
function storedOf(st: MockState, team: string, c: HubChat, i: number): StoredChat {
  const keepNote = refused(st, team, c);
  const versions = c.status === "diverged" ? 3 : 1;
  return { tool: c.tool, id: c.id, title: c.title, project: c.project, author: c.by, by: c.by, parent: "", rev: versions, versions, size: c.size,
    storedSize: c.size * versions, pushedAt: iso(Date.now() - (i * 26 + 2) * HOUR), status: c.status, statusLabel: c.statusLabel, note: "",
    localAccount: MISSING_HERE.includes(c.status) ? "" : "personal", canRead: c.tool !== "agy", canRemove: keepNote === "", keepNote };
}

const storedIn = (st: MockState, team: string, space = "") =>
  st.chatsOf(team, space).filter((c) => c.status !== "local_only").map((c, i) => storedOf(st, team, c, i));

function teamSpace(st: MockState, srv: Server): StoredSpace {
  const base = { server: srv.name, team: srv.team, space: "", plain: false, locked: false };
  if (!st.team(srv.team).joined) {
    return { ...base, size: 0, chats: [], error: `Este equipo aún no está en el grupo ${srv.team}: ve a Servidor → Grupos → Unirme` };
  }
  const chats = storedIn(st, srv.team);
  return { ...base, size: chats.reduce((n, c) => n + c.storedSize, 0), chats, error: "" };
}

/** Los workspaces de tu servidor; uno con frase que aquí no se abrió, sin nada dentro. */
function ownSpaces(st: MockState, server: string): StoredSpace[] {
  return (st.ws.spaces[server] ?? []).map((s) => {
    const locked = s.encrypted && !s.open;
    const chats = locked ? [] : storedIn(st, "", s.name);
    return { server, team: "", space: s.name, plain: !s.encrypted, locked, size: chats.reduce((n, c) => n + c.storedSize, 0), chats, error: "" };
  });
}

function pickSkills(st: MockState): Pick<ServerSkills, "size" | "exts"> {
  const exts = st.manage.remoteExts.map((x) => ({ ...x, favorite: st.manage.isFavorite(`${x.kind}:${x.name}`) }));
  return { size: exts.reduce((n, x) => n + x.storedSize, 0), exts };
}

export function serverContent(st: MockState, name: string): ServerContent {
  const teams = st.servers.filter((s) => s.team);
  const onlyTeams = name === "" && teams.length === st.servers.length && teams.length > 0;
  const personal = onlyTeams ? undefined : st.server(name);
  return { server: personal?.name ?? "", target: personal?.target ?? "", spaces: [...(personal ? ownSpaces(st, personal.name) : []), ...teams.map((s) => teamSpace(st, s))],
    accounts: { deliveries: personal ? st.deliveries : [], error: "" },
    skills: personal ? { ...pickSkills(st), error: "" } : { size: 0, exts: [], error: "" },
    working: { handoffs: personal ? st.handoffs.filter((h) => h.server === personal.name) : [], error: "" } };
}

export function chatVersions(st: MockState, ref: StoredChatRef): ChatVersions {
  const chat = storedIn(st, ref.team, ref.space).find((c) => c.id === ref.id && c.tool === ref.tool);
  if (!chat) throw { message: "no hay ninguna conversación con ese id guardada en el servidor" };
  const versions = Array.from({ length: chat.versions }, (_, i) => ({ n: chat.rev - i, pushedAt: iso(Date.parse(chat.pushedAt) - i * 5 * HOUR),
    by: chat.by, size: chat.size, toolVersion: "2.1.40", withMemory: i === 0 && ref.team === "" }));
  return { chat, versions };
}

/** Por qué no se deja borrar ("" = se puede), como lo dice el motor con las pistas de la app. */
function refused(st: MockState, team: string, c: HubChat): string {
  if (st.handoffs.some((h) => h.chat === c.id && h.tool === c.tool)) {
    return `la conversación ${c.id.slice(0, 8)} está traspasada al servidor vps: no se borra hasta cerrar ese traspaso. Ve a Servidor → Sesiones.`;
  }
  if (team && c.by !== ME) {
    return `esa conversación del grupo no es solo tuya: «${c.title}» (${c.id.slice(0, 8)}) la creó ${c.by} (según el grupo); solo se borra lo que subiste desde este equipo`;
  }
  return "";
}

function reviewLines(head: Line, chosen: HubChat[], onlyCopy: HubChat[], unknown: HubChat[]): Line[] {
  const out: Line[] = [head, { kind: "danger", text: "Se borrarán del servidor, con todas sus versiones:" }, ...chosen.map(chatLine),
    info("Lo de este equipo no se toca: las que están aquí pasan a «Solo aquí».")];
  if (onlyCopy.length > 0) out.push({ kind: "danger", text: `! ${count(onlyCopy.length)} no está en este equipo: si ningún otro equipo la bajó, se pierde para siempre` });
  if (unknown.length > 0) out.push({ kind: "warn", text: `! ${count(unknown.length)} no se pudo comparar con este equipo: no se sabe si lo del servidor está aquí` });
  return out;
}

function removed(st: MockState, team: string, space: string, ids: Set<string>): HubChat[] {
  return st.chatsOf(team, space).filter((c) => !ids.has(c.id) || !MISSING_HERE.includes(c.status))
    .map((c) => (ids.has(c.id) ? withStatus({ ...c, by: "" }, "local_only") : c));
}

const doneLabel = (c: HubChat) => (c.status === "unknown" ? c.statusLabel : c.status === "server_only" ? "Ya no está" : "Solo aquí");

export function chatRemoveSteps(st: MockState, req: ChatRemoveReq): Step[] {
  const srv = st.server(req.server);
  const space = st.spaceOf(req);
  const chosen = st.chatsOf(req.team, space).filter((c) => c.status !== "local_only" && (req.ids.includes(c.id) || req.ids.includes(`${c.tool}:${c.id}`)));
  const no = chosen.length === 0 ? "no hay ninguna conversación con ese id guardada en el servidor" : chosen.map((c) => refused(st, req.team, c)).find(Boolean);
  if (no) return [{ kind: "error", lines: [{ kind: "error", text: no }] }];
  const onlyCopy = chosen.filter((c) => c.status === "server_only");
  const unknown = chosen.filter((c) => c.status === "unknown");
  const newer = chosen.filter((c) => c.status === "server_newer" || c.status === "diverged");
  const title = (c: HubChat) => c.title;
  const place = req.team ? `el grupo ${req.team} (${srv.name})` : `${space} de ${srv.name}`;
  return [
    { kind: "review", lines: reviewLines(spaceHead(srv.name, srv.target, req.team, space), chosen, onlyCopy, unknown) },
    { kind: "confirm", id: "server_chat_rm", danger: true,
      question: { kind: "danger", text: `Se borra de ${place} ${count(chosen.length)}, con todas sus versiones. No se puede deshacer. Lo de este equipo no se toca. ¿Borrar?` },
      remove: { titles: chosen.map(title), onlyCopy: onlyCopy.map(title), newer: newer.map(title), freed: chosen.reduce((n, c) => n + c.size, 0) } },
    { kind: "effect", run: () => st.setChats(req.team, removed(st, req.team, space, new Set(chosen.map((c) => c.id))), space) },
    { kind: "done", lines: chosen.map((c) => ({ kind: "ok", text: `✓ Borrada del servidor ${c.id.slice(0, 8)} «${c.title}» · ${doneLabel(c)}` })) },
  ];
}
