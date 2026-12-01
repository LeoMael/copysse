// Guiones simulados de traer skills de un archivo: qué trae (ExtInspect) e instalarlo. Pistas: con «roto» falla; con «plugin» trae
// también una que es un plugin (no se instala sin allowPlugin).
import type { ExtBundle, ExtBundleItem, ExtImportReq } from "../extBundleTypes";
import type { ExtItem } from "../extTypes";
import type { Line } from "../types";
import { detailOf, extCount, failed, homeOf, installAsks, PLUGIN_CODE } from "./extOps";
import type { Step } from "./runner";
import type { MockState } from "./state";

const info = (text: string): Line => ({ kind: "info", text });

export function extImportSteps(st: MockState, req: ExtImportReq): Step[] {
  if (req.path.includes("roto")) return failed("el paquete está dañado: no coincide su sha256");
  const tool = req.toTool || "claude";
  const account = homeOf(st, tool, req.toAccount);
  const items = bundleItems(req.path).map((b): ExtItem => ({ ...st.manage.exts[2]!, tool, account, scope: account ? "account" : "machine", name: b.name, key: b.key, hash: b.name,
    runsCode: b.runsCode, plugin: b.plugin, hasSecrets: false }));
  const go = items.filter((x) => !x.plugin || req.allowPlugin);
  const review: Step = { kind: "review", lines: [info(`Instalar de ${req.path} en ${tool} (${account || "equipo"}):`), ...go.map((x) => info(`  + ${x.key}`)),
    ...items.filter((x) => !go.includes(x)).map((x): Line => ({ kind: "danger", text: `  x ${x.key}: no se instala — es también un plugin` }))] };
  if (go.length === 0) return [review, { kind: "done", lines: [info("No se instaló nada.")] }];
  return [review, ...installAsks(go, req.withSecrets),
    { kind: "confirm", id: "apply", danger: false, question: info(`¿Instalar ${extCount(go.length)}?`) }, { kind: "install" },
    { kind: "effect", run: () => { st.manage.exts.push(...go); } }, { kind: "done", lines: [{ kind: "ok", text: `Listo: ${go.length} instaladas.` }] }];
}

const bundleItem = (index: number, name: string, code: string[], plugin: boolean): ExtBundleItem => ({ index, kind: "skill", name, key: `skill:${name}`,
  description: "Hace algo útil.", size: 5_100, files: 2, runsCode: code.length > 0, plugin, code, secretNames: [] });

/** Lo que trae un archivo simulado: con «plugin» en el nombre, también una que es un plugin. */
const bundleItems = (path: string): ExtBundleItem[] => [bundleItem(1, "importada", ["script scripts/deploy.sh"], false),
  ...(path.includes("plugin") ? [bundleItem(2, "inocente", [PLUGIN_CODE], true)] : [])];

export function extInspect(path: string, index: number, file: string): ExtBundle {
  if (path.includes("roto")) throw { message: "el paquete está dañado: no coincide su sha256" };
  const items = bundleItems(path);
  const b = items.find((x) => x.index === index) ?? (items.length === 1 ? items[0] : undefined);
  const item = b && ({ tool: "claude", account: "", scope: "account", kind: b.kind, name: b.name, origin: "user", project: "", key: b.key, version: "", description: b.description, path: "",
    size: b.size, hash: b.name, runsCode: b.runsCode, plugin: b.plugin, hasSecrets: false, copyable: false, removable: false, favorite: false, warnings: [] } satisfies ExtItem);
  return { path, tool: "claude", host: "macbook", createdAt: "2026-11-30T10:00:00Z", encrypted: false, items, warnings: [],
    detail: item && b ? { ...detailOf(item, file), code: b.code } : null };
}
