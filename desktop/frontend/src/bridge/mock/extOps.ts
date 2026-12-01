// Guiones simulados de Gestión → Skills (listar, comparar, ver, copiar, exportar, importar, papelera y favoritas). Pistas: «desplegar»
// ejecuta código (confirmación de peligro al copiarla); importar un archivo con «roto» falla.
import type {
  ExtCopyReq, ExtDetail, ExtExportReq, ExtFavorite, ExtInventory, ExtItem, ExtKind, ExtMatrix, ExtMatrixRow, ExtRef, ExtTrash,
} from "../extTypes";
import type { Line } from "../types";
import { countText, formatSize } from "../../lib/format";
import { contentOf } from "./extData";
import type { Step } from "./runner";
import type { MockState } from "./state";

const DAY = 86_400_000;
const MIN_PASSPHRASE = 12;
const info = (text: string): Line => ({ kind: "info", text });
export const extCount = (n: number) => countText(n, "extensión", "extensiones");
export const failed = (text: string): Step[] => [{ kind: "error", lines: [{ kind: "error", text }] }];

const withFavorite = (st: MockState, x: ExtItem): ExtItem => ({ ...x, favorite: st.manage.isFavorite(x.key) });

export function extList(st: MockState): ExtInventory {
  const accounts = st.accounts.filter((a) => ["claude", "codex", "agy"].includes(a.tool)).map((a) => ({ tool: a.tool, account: a.name }));
  return { items: st.manage.exts.map((x) => withFavorite(st, x)), accounts, warnings: [] };
}

/** La extensión que nombra ref, o un rechazo. */
export function findExt(st: MockState, r: ExtRef): ExtItem {
  const x = st.manage.exts.find((e) => e.tool === r.tool && e.account === r.account && e.scope === r.scope && e.kind === r.kind && e.name === r.name && e.origin === r.origin);
  if (!x) throw { message: `no encuentro ${r.kind}:${r.name}` };
  return x;
}

/** Las elegidas, todas de una cuenta. */
export function pickExts(st: MockState, refs: ExtRef[]): ExtItem[] {
  if (refs.length === 0) throw { message: "elige al menos una extensión" };
  if (new Set(refs.map((r) => r.tool)).size > 1 || new Set(refs.map((r) => r.account).filter(Boolean)).size > 1) throw { message: "elige extensiones de una sola cuenta" };
  return refs.map((r) => findExt(st, r));
}

export function extMatrix(st: MockState, tool: string): ExtMatrix {
  const items = st.manage.exts.filter((x) => !tool || x.tool === tool).map((x) => withFavorite(st, x));
  const columns = [...new Map(items.map((x) => [`${x.tool}/${x.account}`, { tool: x.tool, account: x.account, scope: x.scope }])).values()];
  const rows = [...new Set(items.map((x) => `${x.key}\0${x.origin}`))].map((id): ExtMatrixRow => {
    const all = items.filter((x) => `${x.key}\0${x.origin}` === id);
    const first = all[0]!;
    const cells = columns.map((c): ExtMatrixRow["cells"][number] => {
      const item = all.find((x) => x.tool === c.tool && x.account === c.account) ?? null;
      if (!item) return { state: "missing", item };
      return { state: !item.copyable ? "info" : item.hash === first.hash ? "same" : "differs", item };
    });
    return { key: first.key, kind: first.kind, name: first.name, origin: first.origin, scope: first.scope, project: "", cells };
  });
  return { columns, rows, warnings: [] };
}

export function detailOf(item: ExtItem, file: string): ExtDetail {
  const main = item.kind === "skill" ? "SKILL.md" : `${item.name}.md`;
  const files = [{ path: main, size: 600, executable: false, binary: false },
    ...(item.runsCode ? [{ path: "scripts/deploy.sh", size: 1_900, executable: true, binary: false }, { path: "logo.png", size: 9_000, executable: false, binary: true }] : [])];
  const path = file || main;
  const f = files.find((x) => x.path === path);
  if (!f) throw { message: `${item.key} no tiene ese archivo` };
  const text = path === main ? contentOf(item.name) : f.binary ? "" : "#!/bin/sh\nset -eu\nrsync -a ./dist vps:/srv/app\n";
  return { item, files, content: item.origin === "user" ? { path, text, binary: f.binary, truncated: false, redacted: item.hasSecrets } : null,
    code: item.runsCode ? ["scripts/deploy.sh (ejecutable)"] : [], remote: null, warnings: [] };
}

export const extShow = (st: MockState, ref: ExtRef, file: string) => detailOf(withFavorite(st, findExt(st, ref)), file);

export const PLUGIN_CODE = "plugin, .claude-plugin/plugin.json: SessionStart ejecuta «touch x»";

/** Instalar plugins (allowPlugin): qué se ejecutará y cuándo, de peligro. */
export function pluginAsk(items: { key: string; plugin: boolean }[]): Step[] {
  const plugins = items.filter((x) => x.plugin);
  if (plugins.length === 0) return [];
  return [{ kind: "confirm", id: "ext_plugin", danger: true, code: plugins.map((x) => ({ key: x.key, detail: PLUGIN_CODE })),
    question: { kind: "danger", text: `${plugins.map((x) => x.key).join(", ")} es también un plugin: se ejecutará al abrir la siguiente sesión, sin usar la skill: SessionStart ejecuta «touch x». ¿Instalar de todos modos?` } }];
}

/** La cuenta donde vive lo que se instala: "" (del equipo) solo en la principal de Antigravity; las añadidas están aisladas. */
export function homeOf(st: MockState, tool: string, account: string): string {
  const name = account || st.resolveAccount(tool, "");
  return tool === "agy" && st.accounts.some((a) => a.tool === tool && a.name === name && a.main) ? "" : name;
}

/** Las confirmaciones de instalar: qué ejecutan y los secretos, de peligro. */
export function installAsks(items: ExtItem[], withSecrets: boolean): Step[] {
  const code = items.filter((x) => x.runsCode);
  const secret = withSecrets ? items.filter((x) => x.hasSecrets) : [];
  return [
    ...pluginAsk(items),
    ...(code.length ? [{ kind: "confirm", id: "runs_code", danger: true, code: code.map((x) => ({ key: x.key, detail: "scripts/deploy.sh (ejecutable)" })),
      question: { kind: "danger", text: `${extCount(code.length)} ejecuta código cuando se usa. ¿Instalarla?` } } as Step] : []),
    ...(secret.length ? [{ kind: "confirm", id: "with_secrets", danger: true, secrets: ["DEPLOY_TOKEN"],
      question: { kind: "danger", text: "Se copiarán también los valores secretos. ¿Continuar?" } } as Step] : []),
  ];
}

export function extCopySteps(st: MockState, req: ExtCopyReq): Step[] {
  const items = pickExts(st, req.refs);
  const to = req.toAccount || st.resolveAccount(req.toTool, "");
  const home = homeOf(st, req.toTool, to);
  if (items.some((x) => x.tool === req.toTool && x.account === home)) throw { message: "el origen y el destino son la misma cuenta" };
  const here = (x: ExtItem) => st.manage.exts.find((e) => e.tool === req.toTool && e.account === home && e.key === x.key);
  const write = items.filter((x) => (!here(x) || req.replace) && (!x.plugin || req.allowPlugin));
  const copy = () => {
    st.manage.exts = st.manage.exts.filter((e) => !write.some((x) => here(x) === e));
    for (const x of write) st.manage.exts.push({ ...x, tool: req.toTool, account: home, scope: home ? "account" : "machine" });
  };
  const lines = items.map((x) => info(`  ${write.includes(x) ? "+" : "="} ${x.key}  ${formatSize(x.size)}`));
  const plan: Step = { kind: "review", lines: [info(`Copiar a ${req.toTool} (${to}):`), ...lines] };
  if (write.length === 0) return [plan, { kind: "done", lines: [info("Nada que hacer: ya estaba allí.")] }];
  return [plan, ...installAsks(write, req.withSecrets), { kind: "confirm", id: "apply", danger: false, question: info(`¿Copiar ${extCount(write.length)}?`) },
    { kind: "install" }, { kind: "effect", run: copy }, { kind: "done", lines: [{ kind: "ok", text: `Listo: ${write.length} instaladas.` },
      info("Abre una sesión nueva de la herramienta para que cargue lo instalado.")] }];
}

export function extExportSteps(st: MockState, req: ExtExportReq, passphrase: string): Step[] {
  const items = pickExts(st, req.refs);
  if (req.withSecrets && passphrase.length < MIN_PASSPHRASE) throw { message: `la frase de paso debe tener al menos ${MIN_PASSPHRASE} caracteres` };
  const out = req.out || `/home/mael/extensiones-${items[0]!.tool}-20261130-1000.copysse`;
  return [{ kind: "review", lines: [info(`Guardar en ${out}:`), ...items.map((x) => info(`  • ${x.key}  ${formatSize(x.size)}`))] },
    ...(req.withSecrets ? [{ kind: "confirm", id: "with_secrets", danger: true, secrets: ["DEPLOY_TOKEN"],
      question: { kind: "danger", text: "El paquete llevará los valores secretos, cifrados con tu frase de paso. ¿Continuar?" } } as Step] : []),
    { kind: "confirm", id: "create", danger: false, question: info(`¿Crear ${out}?`) },
    { kind: "done", lines: [{ kind: "ok", text: `Listo: ${out} (${formatSize(items.reduce((n, x) => n + x.size, 0))}, permisos 600)` }] }];
}

function trashExts(st: MockState, items: ExtItem[]): void {
  st.manage.exts = st.manage.exts.filter((x) => !items.includes(x));
  for (const x of items) {
    st.manage.extTrash.unshift({ item: x, entry: { id: st.manage.trashId("x"), tool: x.tool, account: x.account, scope: x.scope, kind: x.kind, name: x.name, key: x.key,
      description: x.description, size: x.size, path: x.path, deletedAt: new Date().toISOString(), expiresAt: new Date(Date.now() + 30 * DAY).toISOString(), problem: "" } });
  }
}

export function extRemoveSteps(st: MockState, refs: ExtRef[]): Step[] {
  if (refs.length === 0) throw { message: "elige al menos una extensión" };
  const items = refs.map((r) => findExt(st, r));
  const no = items.find((x) => !x.removable);
  if (no) return failed(`esa extensión no se puede borrar (${no.key}): no es solo tuya`);
  return [{ kind: "review", lines: [info("A la papelera:"), ...items.map((x) => info(`  - ${x.key}  ${formatSize(x.size)}  ${x.path}`))] },
    { kind: "confirm", id: "ext_rm", danger: false, question: info(`¿Mover ${extCount(items.length)} a la papelera? Se puede recuperar durante 30 días.`) },
    { kind: "effect", run: () => trashExts(st, items) }, { kind: "done", lines: items.map((x) => ({ kind: "ok", text: `✓ En la papelera: ${x.key}` })) }];
}

export function extTrash(st: MockState): ExtTrash {
  const entries = st.manage.extTrash.map((t) => t.entry);
  return { entries, size: entries.reduce((n, e) => n + e.size, 0), broken: 0, warnings: [] };
}

export function extRestoreSteps(st: MockState, ids: string[]): Step[] {
  const found = st.manage.extTrash.filter((t) => ids.includes(t.entry.id));
  if (found.length === 0) return failed("no está en la papelera");
  return [{ kind: "effect", run: () => { st.manage.exts.push(...found.map((t) => t.item)); st.manage.extTrash = st.manage.extTrash.filter((t) => !found.includes(t)); } },
    { kind: "done", lines: found.map((t) => ({ kind: "ok", text: `✓ Restaurada: ${t.entry.key} → ${t.entry.path}` })) }];
}

export function extEmptySteps(st: MockState, olderThanDays: number): Step[] {
  const found = st.manage.extTrash.filter((t) => olderThanDays === 0 || Date.now() - Date.parse(t.entry.deletedAt) >= olderThanDays * DAY);
  if (found.length === 0) return [{ kind: "done", lines: [info("No hay nada que borrar de la papelera.")] }];
  const size = found.reduce((n, t) => n + t.entry.size, 0);
  return [{ kind: "review", lines: [{ kind: "danger", text: "Se borrarán para siempre de la papelera:" }, ...found.map((t) => info(`  ${t.entry.key}`))] },
    { kind: "confirm", id: "trash_empty", danger: true, trash: { titles: found.map((t) => t.entry.key), size },
      question: { kind: "danger", text: `Se borra para siempre ${extCount(found.length)} de la papelera. No se puede deshacer. ¿Borrar?` } },
    { kind: "effect", run: () => { st.manage.extTrash = st.manage.extTrash.filter((t) => !found.includes(t)); } },
    { kind: "done", lines: [{ kind: "ok", text: `✓ ${countText(found.length, "extensión borrada", "extensiones borradas")} para siempre (${formatSize(size)})` }] }];
}

export function setFavorite(st: MockState, kind: ExtKind, name: string, on: boolean): ExtFavorite[] {
  const key = `${kind}:${name.toLowerCase()}`;
  const rest = st.manage.favorites.filter((f) => f.key !== key);
  st.manage.favorites = on ? [...rest, { kind, name, key }].sort((a, b) => a.key.localeCompare(b.key)) : rest;
  return st.manage.favorites;
}
