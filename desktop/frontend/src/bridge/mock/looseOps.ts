// Guiones simulados de lo suelto. Pista: «frase incorrecta» no abre nada.
import { formatSize } from "../../lib/format";
import type { Line } from "../types";
import type { LooseItem, LooseKind, LoosePullReq, LoosePushReq } from "../workspaceTypes";
import type { Step } from "./runner";
import { WRONG_PHRASE } from "./spacesState";
import type { MockState } from "./state";
import { ME } from "./teamData";

const info = (text: string): Line => ({ kind: "info", text });
const ok = (text: string): Line => ({ kind: "ok", text });
const KIND: Record<LooseKind, string> = { chat: "Conversación", skill: "Extensión", account: "Cuenta" };
const lock = (x: LooseItem) => (x.mode === "plain" ? "SIN CIFRAR" : "con frase");
const line = (x: LooseItem) => info(`  ${x.id}  ${KIND[x.kind]} ${x.label || x.title ? `«${x.label || x.title}»` : "(sin nombre)"}  ${lock(x)} · ${formatSize(x.size)}`);

export function looseList(st: MockState, server: string): LooseItem[] {
  st.ws.reach(st.server(server).name);
  return [...st.ws.loose].sort((a, b) => b.createdAt.localeCompare(a.createdAt));
}

/** Lo que se sube: su título y su tamaño aquí. */
function sources(st: MockState, req: LoosePushReq): { title: string; size: number }[] {
  if (req.kind === "account") return [{ title: `${req.tool} · ${req.account || "principal"}`, size: 2_100 }];
  if (req.kind === "skill") return req.refs.map((r) => ({ title: r.name, size: 6_200 }));
  const list = st.sessions[st.sessionKey(req.tool, req.account)] ?? [];
  return req.ids.map((id) => { const s = list.find((x) => x.id === id); return { title: s?.title || "(sin título)", size: s?.size ?? 1_000 }; });
}

export function loosePushSteps(st: MockState, req: LoosePushReq, phrase: string): Step[] {
  const srv = st.server(req.server);
  if (req.plain && req.kind === "account") throw { message: "una cuenta nunca se guarda sin cifrar: escribe una frase de entrega" };
  if (!req.plain && phrase.length < 12) throw { message: "la frase de paso debe tener al menos 12 caracteres" };
  const now = Date.now();
  const items = sources(st, req).map(({ title, size }): LooseItem => ({
    id: `l-${Math.random().toString(16).slice(2, 10).padEnd(8, "0")}`, kind: req.kind, mode: req.plain ? "plain" : "passphrase", label: req.label, size,
    createdAt: new Date(now).toISOString(), ...(req.plain ? { title, tool: req.tool, by: ME } : {}),
    ...(req.kind === "account" ? { expiresAt: new Date(now + (req.ttlHours || 24) * 3_600_000).toISOString() } : {}) }));
  if (items.length === 0) throw { message: "elige qué subir" };
  return [
    { kind: "review", lines: [info(`Servidor ${srv.name} (${srv.target}), suelto:`), req.plain
      ? { kind: "danger", text: "Van SIN CIFRAR, con su título, su proyecto y quién las subió a la vista." }
      : info("Van cifradas con una frase tuya; en el servidor solo se verá qué son, su fecha y su tamaño."), ...items.map(line)] },
    req.plain
      ? { kind: "confirm", id: "loose_plain", danger: true, question: { kind: "danger", text: `Va SIN CIFRAR: quien administre ${srv.name} podrá leerlo. ¿Subirlo así?` } }
      : { kind: "confirm", danger: false, question: info(`¿Subir ${items.length === 1 ? "1 cosa" : `${items.length} cosas`} a ${srv.name}?`) },
    { kind: "effect", run: () => { st.ws.loose.unshift(...items); } },
    { kind: "done", lines: items.map((x) => ok(`✓ ${KIND[x.kind]} ${x.id} subida a ${srv.name} (${lock(x)}).`)) },
  ];
}

export function loosePullSteps(st: MockState, req: LoosePullReq, phrase: string): Step[] {
  const srv = st.server(req.server);
  const x = st.ws.loose.find((i) => i.id === req.id);
  if (!x) return [{ kind: "error", lines: [{ kind: "error", text: `no hay nada suelto con el id ${req.id}` }] }];
  if (x.mode === "passphrase" && (!phrase || phrase === WRONG_PHRASE)) return [{ kind: "error", lines: [{ kind: "error", text: "esa no es su frase" }] }];
  const used = x.kind === "account" ? [ok("✓ Se borró del servidor.")] : [];
  return [
    { kind: "review", lines: [info(`Bajar de ${srv.name}, suelto:`), line(x)] },
    { kind: "confirm", danger: false, question: info("¿Instalarlo en este equipo?") },
    { kind: "install" },
    { kind: "effect", run: () => { if (x.kind === "account") st.ws.loose = st.ws.loose.filter((i) => i !== x); } },
    { kind: "done", resume: x.kind === "chat" ? ["claude --resume 7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6"] : [], lines: [ok(`✓ ${KIND[x.kind]} instalada.`), ...used] },
  ];
}

export function looseRemoveSteps(st: MockState, server: string, ids: string[]): Step[] {
  const srv = st.server(server);
  const items = st.ws.loose.filter((x) => ids.includes(x.id));
  if (items.length === 0) throw { message: "elige qué borrar" };
  return [
    { kind: "review", lines: [info(`Servidor ${srv.name} (${srv.target}), suelto`), { kind: "danger", text: "Se borrarán del servidor:" }, ...items.map(line)] },
    { kind: "confirm", id: "loose_rm", danger: true, question: { kind: "danger", text: `Se borra de ${srv.name}, para todos tus equipos. No se puede deshacer. ¿Borrar?` } },
    { kind: "effect", run: () => { st.ws.loose = st.ws.loose.filter((x) => !items.includes(x)); } },
    { kind: "done", lines: [ok(`✓ ${items.length === 1 ? "1 borrada" : `${items.length} borradas`} de ${srv.name}.`)] },
  ];
}
