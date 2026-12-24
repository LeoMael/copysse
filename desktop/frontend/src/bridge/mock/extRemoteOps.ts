// Guiones simulados de las skills en tu espacio personal (subir, traer, ver y borrar del servidor). Pistas: «desplegar» se separó
// (solo se toca con replace) y lleva posibles secretos; «traducir» solo está en el servidor.
import type { ExtDetail, ExtItem, ExtPullReq, ExtPushReq, ExtRemoteRemoveReq, RemoteExt, RemoteExtList } from "../extTypes";
import type { Line } from "../types";
import { formatSize } from "../../lib/format";
import { detailOf, extCount, homeOf, pickExts, pluginAsk } from "./extOps";
import type { Step } from "./runner";
import { STATUS_LABEL } from "./serverData";
import type { MockState } from "./state";
import { ME } from "./teamData";

const info = (text: string): Line => ({ kind: "info", text });
const PULLABLE = ["server_only", "server_newer"];

const inSpace = (st: MockState, req: { server: string; space: string }) => {
  const space = st.spaceOf(req);
  return st.manage.remoteExts.filter((x) => x.space === space);
};

export function remoteList(st: MockState, server: string, space: string): RemoteExtList {
  const exts = inSpace(st, { server, space }).map((x) => ({ ...x, favorite: st.manage.isFavorite(`${x.kind}:${x.name}`) }));
  return { server: st.server(server).name, size: exts.reduce((n, x) => n + x.storedSize, 0), exts };
}

function findRemote(st: MockState, at: { server: string; space: string }, ref: string): RemoteExt {
  const x = inSpace(st, at).find((e) => e.ref === ref || e.key === ref);
  if (!x) throw { message: `la extensión cambió mientras tanto (${ref}): ya no está en el servidor. No se hizo nada` };
  return x;
}

/** Como si fuera una de aquí, sin cuenta. */
const itemOf = (x: RemoteExt): ExtItem => ({ tool: x.tool, account: "", scope: "account", kind: x.kind, name: x.name, origin: "user", project: "", key: `${x.kind}:${x.name}`,
  version: "", description: x.description, path: "", size: x.bytes, hash: x.ref, runsCode: x.runsCode, plugin: x.plugin, hasSecrets: x.withSecrets, copyable: false, removable: false,
  favorite: x.favorite, warnings: [] });

export function remoteShow(st: MockState, server: string, space: string, ref: string, file: string): ExtDetail {
  const remote = findRemote(st, { server, space }, ref);
  return { ...detailOf(itemOf(remote), file), remote };
}

function pushed(st: MockState, space: string, items: ExtItem[]): void {
  const rev = Math.max(0, ...st.manage.remoteExts.map((x) => x.rev)) + 1;
  for (const x of items) {
    const key = `${x.tool}:${x.kind}:${x.name}`;
    const old = st.manage.remoteExts.find((e) => e.key === key && e.space === space);
    const next: RemoteExt = { space, tool: x.tool, kind: x.kind, name: x.name, key, ref: `${key}@${rev}`, description: x.description, status: "up_to_date", statusLabel: STATUS_LABEL.up_to_date,
      note: "", account: x.account, scope: x.scope, bytes: x.size, files: 3, runsCode: x.runsCode, plugin: x.plugin, withSecrets: x.hasSecrets, rev, versions: (old?.versions ?? 0) + 1,
      size: Math.round(x.size / 3), storedSize: Math.round(x.size / 3) + (old?.storedSize ?? 0), author: old?.author ?? ME, by: ME, pushedAt: new Date().toISOString(), favorite: false };
    st.manage.remoteExts = [next, ...st.manage.remoteExts.filter((e) => e.key !== key || e.space !== space)];
  }
}

export function extPushSteps(st: MockState, req: ExtPushReq): Step[] {
  const srv = st.server(req.server);
  const mine = (x: ExtItem) => x.tool === req.fromTool && (!req.fromAccount || x.account === req.fromAccount || x.scope === "machine");
  const chosen = req.fav ? st.manage.exts.filter((x) => mine(x) && st.manage.isFavorite(x.key)) : pickExts(st, req.refs);
  const space = st.spaceOf(req);
  const there = (x: ExtItem) => inSpace(st, req).find((r) => r.key === `${x.tool}:${x.kind}:${x.name}`);
  const kept = chosen.filter((x) => there(x)?.status === "diverged" && !req.replace);
  const secret = chosen.filter((x) => x.hasSecrets && !req.withSecrets && !kept.includes(x));
  const go = chosen.filter((x) => !kept.includes(x) && !secret.includes(x) && there(x)?.status !== "up_to_date");
  const review: Step = { kind: "review", lines: [info(`Subir a ${space} de ${srv.name}:`), ...go.map((x) => info(`  ↑ ${x.key}  ${formatSize(x.size)}`)),
    ...kept.map((x): Line => ({ kind: "warn", text: `! ${x.key} es distinta en el servidor: no se toca` })),
    ...secret.map((x): Line => ({ kind: "warn", text: `! ${x.key} no se sube: lleva posibles secretos` }))] };
  if (go.length === 0) return [review, { kind: "done", lines: [info("0 subidas.")] }];
  const risky = go.filter((x) => x.hasSecrets);
  return [review,
    ...(risky.length ? [{ kind: "confirm", id: "with_secrets", danger: true, secrets: ["Token (1)"],
      question: { kind: "danger", text: `${extCount(risky.length)} lleva posibles secretos y viajará entera (cifrada para ese workspace). ¿Continuar?` } } as Step] : []),
    { kind: "confirm", id: "ext_push", danger: false, question: info(`¿Subir ${extCount(go.length)} a ${space} de ${srv.name}?`) },
    { kind: "effect", run: () => pushed(st, space, go) }, { kind: "done", lines: go.map((x) => ({ kind: "ok", text: `✓ Subida ${x.key}` })) }];
}

function installed(st: MockState, items: RemoteExt[], req: ExtPullReq): void {
  for (const x of items) {
    const tool = req.toTool || x.tool;
    const account = homeOf(st, tool, req.toAccount);
    const scope = account ? "account" : "machine";
    st.manage.exts = st.manage.exts.filter((e) => !(e.tool === tool && e.account === account && e.key === `${x.kind}:${x.name}`));
    st.manage.exts.push({ ...itemOf(x), tool, account, scope, copyable: true, removable: true, path: `/home/mael/.${tool}/skills/${x.name}` });
    st.manage.remoteExts = st.manage.remoteExts.map((r) => (r.key === x.key ? { ...r, status: "up_to_date", statusLabel: STATUS_LABEL.up_to_date, account, scope } : r));
  }
}

export function extPullSteps(st: MockState, req: ExtPullReq): Step[] {
  const srv = st.server(req.server);
  if (!req.refs.length && !req.fav && !req.all) throw { message: "elige qué extensiones traer" };
  const chosen = req.refs.length ? req.refs.map((r) => findRemote(st, req, r)) : st.manage.remoteExts.filter((x) => req.all || st.manage.isFavorite(`${x.kind}:${x.name}`));
  const go = chosen.filter((x) => (PULLABLE.includes(x.status) || (x.status === "diverged" && req.replace)) && (!x.plugin || req.allowPlugin));
  const review: Step = { kind: "review", lines: [info(`Instalar de tu espacio de ${srv.name}:`), ...go.map((x) => info(`  + ${x.key}  ${formatSize(x.bytes)}`)),
    ...chosen.filter((x) => x.status === "diverged" && !req.replace).map((x): Line => ({ kind: "warn", text: `! ${x.key} es distinta en este equipo: no se toca` }))] };
  if (go.length === 0) return [review, { kind: "done", lines: [info("0 instaladas.")] }];
  const code = go.filter((x) => x.runsCode);
  return [review, ...pluginAsk(go),
    ...(code.length ? [{ kind: "confirm", id: "runs_code", danger: true, code: code.map((x) => ({ key: x.key, detail: "scripts/deploy.sh (ejecutable)" })),
      question: { kind: "danger", text: `${extCount(code.length)} ejecuta código cuando se usa (arriba se ve qué). ¿Instalarla?` } } as Step] : []),
    { kind: "confirm", id: "ext_pull", danger: false, question: info(`¿Instalar ${extCount(go.length)} de tu espacio de ${srv.name}?`) },
    { kind: "install" }, { kind: "effect", run: () => installed(st, go, req) }, { kind: "done", lines: go.map((x) => ({ kind: "ok", text: `✓ Instalada ${x.key}` })) }];
}

export function extRemoteRemoveSteps(st: MockState, req: ExtRemoteRemoveReq): Step[] {
  const srv = st.server(req.server);
  if (req.refs.length === 0) throw { message: "elige al menos una extensión" };
  const items = req.refs.map((r) => findRemote(st, req, r));
  const names = (list: RemoteExt[]) => list.map((x) => x.name);
  const freed = items.reduce((n, x) => n + x.storedSize, 0);
  return [
    { kind: "review", lines: [info(`Servidor ${srv.name} (${srv.target}), ${st.spaceOf(req)}`), { kind: "danger", text: "Se borrarán del servidor, con todas sus versiones:" }, ...items.map((x) => info(`  ${x.key}  ${x.statusLabel}`))] },
    { kind: "confirm", id: "server_ext_rm", danger: true,
      remove: { titles: names(items), onlyCopy: names(items.filter((x) => x.status === "server_only")), newer: names(items.filter((x) => x.status === "server_newer" || x.status === "diverged")), freed },
      question: { kind: "danger", text: `Se borra de ${st.spaceOf(req)} de ${srv.name} ${extCount(items.length)}, con todas sus versiones. No se puede deshacer. Lo de este equipo no se toca. ¿Borrar?` } },
    { kind: "effect", run: () => { st.manage.remoteExts = st.manage.remoteExts.filter((x) => !items.some((i) => i.key === x.key && i.space === x.space)); } },
    { kind: "done", lines: items.map((x) => ({ kind: "ok", text: `✓ Borrada del servidor ${x.key}` })) },
  ];
}
