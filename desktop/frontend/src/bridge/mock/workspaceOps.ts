// Guiones simulados de los workspaces y del resumen del servidor. Pista: «frase incorrecta» no abre ninguno.
import { formatSize } from "../../lib/format";
import type { ServerSummary, Workspace, WorkspaceList } from "../workspaceTypes";
import type { Line } from "../types";
import type { Step } from "./runner";
import { serverSessions, serverStatus } from "./remoteSessionOps";
import { newSpace, WRONG_PHRASE, type MockSpace } from "./spacesState";
import type { MockState } from "./state";

const info = (text: string): Line => ({ kind: "info", text });
const ok = (text: string): Line => ({ kind: "ok", text });
const NAME_RE = /^[a-z0-9][a-z0-9-]{0,31}$/;
const lock = (s: MockSpace) => (s.encrypted ? "con frase" : "SIN CIFRAR");

function viewOf(st: MockState, server: string, s: MockSpace, items: boolean): Workspace {
  const chats = st.chatsOf("", s.name).filter((c) => c.status !== "local_only");
  const skills = st.manage.remoteExts.filter((x) => x.space === s.name);
  const readable = s.open || !s.encrypted;
  return { name: s.name, kind: s.name === "personal" ? "personal" : "workspace", encrypted: s.encrypted, open: readable, downgraded: s.downgraded, plainOk: s.plainOk,
    lastUsed: st.ws.last[server] === s.name, createdAt: s.createdAt, objects: chats.length + skills.length,
    size: chats.reduce((n, c) => n + c.size, 0) + skills.reduce((n, x) => n + x.storedSize, 0),
    accounts: st.deliveries.filter((d) => d.space === s.name && d.state === "pending").length, error: "",
    ...(items && readable ? { chats: chats.length, skills: skills.length } : {}) };
}

const looseTotal = (st: MockState) => ({ items: st.ws.loose.length, size: st.ws.loose.reduce((n, x) => n + x.size, 0) });

export function workspaces(st: MockState, name: string, items: boolean): WorkspaceList {
  const { name: server } = st.server(name);
  st.ws.reach(server);
  return { server, last: st.ws.last[server] ?? "", workspaces: (st.ws.spaces[server] ?? []).map((s) => viewOf(st, server, s, items)), loose: looseTotal(st) };
}

export function serverSummary(st: MockState, name: string): ServerSummary {
  const list = workspaces(st, name, true);
  const srv = st.server(name);
  srv.connection = "connected";
  const sessions = serverSessions(st, srv.name, false);
  const status = serverStatus(st, srv.name);
  return { server: srv.name, connection: srv.connection, workspaces: list.workspaces, loose: list.loose,
    teams: st.servers.filter((s) => s.team).map((s) => ({ team: s.team, server: s.name })),
    sessions: { handoffs: sessions.handoffs.length, open: sessions.sessions.filter((c) => c.state === "open").length, processes: sessions.processes.length, missing: sessions.missing },
    status: { copysseState: status.copysse.state, user: status.user, dedicated: status.dedicated, canRoot: status.canRoot },
    accounts: { pending: st.deliveries.filter((d) => d.state === "pending").length, expired: st.deliveries.filter((d) => d.state === "expired").length }, errors: {} };
}

export function workspaceNewSteps(st: MockState, server: string, name: string, encrypted: boolean, phrase: string): Step[] {
  const srv = st.server(server);
  if (!NAME_RE.test(name)) throw { message: "el nombre del workspace solo puede llevar minúsculas, números y guiones" };
  if (encrypted && phrase.length < 12) throw { message: "la frase de paso debe tener al menos 12 caracteres" };
  const list = (st.ws.spaces[srv.name] ??= []);
  if (list.some((s) => s.name === name)) return [{ kind: "error", lines: [{ kind: "error", text: `ya hay un workspace «${name}» en ${srv.name}` }] }];
  const made = newSpace(name, encrypted);
  const ask: Step[] = encrypted ? [] : [
    { kind: "review", lines: [info(`Servidor ${srv.name} (${srv.target}), workspace ${name}: se crea SIN CIFRAR.`)] },
    { kind: "confirm", id: "plain_space", danger: true, question: { kind: "danger",
      text: `«${name}» se crea SIN CIFRAR: quien administre ${srv.name}, o entre con ese usuario, podrá leer todo lo que subas y cambiarlo sin que se note. ¿Crearlo?` } },
  ];
  return [...ask, { kind: "effect", run: () => { list.push(made); st.ws.last[srv.name] = name; } },
    { kind: "done", lines: [ok(`✓ Workspace ${name} creado en ${srv.name} (${lock(made)}). Es el que se usa desde ahora.`)] }];
}

export function workspaceOpenSteps(st: MockState, server: string, name: string, phrase: string): Step[] {
  const srv = st.server(server);
  const s = st.ws.find(srv.name, name);
  if (s.encrypted && !s.open && (!phrase || phrase === WRONG_PHRASE)) {
    return [{ kind: "error", lines: [{ kind: "error", text: `esa no es la frase del workspace ${s.name}` }] }];
  }
  return [{ kind: "effect", run: () => { s.open = true; st.ws.last[srv.name] = s.name; } },
    { kind: "done", lines: [ok(`✓ ${s.name} de ${srv.name}, abierto en este equipo. Es el que se usa desde ahora.`)] }];
}

export function workspaceRemoveSteps(st: MockState, server: string, name: string): Step[] {
  const srv = st.server(server);
  const s = st.ws.find(srv.name, name);
  const v = viewOf(st, srv.name, s, true);
  const run = () => {
    st.ws.spaces[srv.name] = st.ws.spaces[srv.name]!.filter((x) => x !== s);
    if (st.ws.last[srv.name] === s.name) delete st.ws.last[srv.name];
    st.manage.remoteExts = st.manage.remoteExts.filter((x) => x.space !== s.name);
    st.deliveries = st.deliveries.filter((d) => d.space !== s.name);
    delete st.ws.chats[s.name];
  };
  return [
    { kind: "review", lines: [info(`Servidor ${srv.name} (${srv.target}), workspace ${s.name}`), { kind: "danger", text: "Se borra entero del servidor:" },
      info(`  ${s.name} ${lock(s)} · ${formatSize(v.size)}`), info("Lo que cualquier equipo ya bajó se queda como está.")] },
    { kind: "confirm", id: "space_rm", danger: true, question: { kind: "danger", text: `Se borra el workspace ${s.name} de ${srv.name}, con todo lo que tiene. No se puede deshacer. ¿Borrar?` } },
    { kind: "effect", run },
    { kind: "done", lines: [ok(`✓ Workspace ${s.name} borrado de ${srv.name} (${formatSize(v.size)}).`)] },
  ];
}
