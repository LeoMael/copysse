// Guiones simulados de exportar e importar sesiones.
import { countText } from "../../lib/format";
import type { ExportReq, ImportReq, Line, Session } from "../types";
import type { Step } from "./runner";
import type { MockState } from "./state";

export const PKG_CWD = "/home/ana/proyectos/api";
const LOCAL_CWD = "/home/mael/proyectos/api";
const MB = 1_000_000;

const info = (text: string): Line => ({ kind: "info", text });

/** La herramienta sabe tapar lo tuyo en sus registros (ShareScrubber). */
const canScrub = (tool: string) => tool === "claude" || tool === "codex";

/** Lo que dice la vista previa según para quién sea el archivo. */
function shareReview(req: ExportReq): Line[] {
  if (!req.share) return [info("El archivo lleva tu email y tus instrucciones; si es para otra persona, marca «Es para otra persona»")];
  if (!canScrub(req.tool)) return [info("Es para otra persona:"), { kind: "danger", text: "! copysse no sabe revisar esta conversación: viaja tal cual" }];
  return [
    info("Es para otra persona:"),
    info("se taparon: 2 registros con tus instrucciones o la memoria, 1 dato de tu cuenta"),
    { kind: "danger", text: "! posibles secretos: 1 llave de AWS (AKIA)" },
  ];
}

function shareConfirm(req: ExportReq): Step[] {
  if (!req.share || canScrub(req.tool)) return [];
  return [{ kind: "confirm", id: "experimental", danger: true, question: { kind: "danger",
    text: `copysse no sabe revisar las conversaciones de ${req.tool}: quien reciba el archivo las tendrá tal cual. ¿Crearlo?` } }];
}

export function exportSteps(st: MockState, req: ExportReq): Step[] {
  if (req.ids.length === 0) throw { message: "Elige al menos una sesión." };
  const all = st.listSessions(req.tool, req.account, req.project, req.project === "").items;
  const chosen = all.filter((s) => req.ids.includes(s.id));
  if (chosen.length === 0) throw { message: "No hay sesiones que exportar con esa selección." };
  const size = chosen.reduce((n, s) => n + s.size, 0);
  const review: Line[] = [
    info(`Herramienta: ${req.tool} · cuenta: ${st.resolveAccount(req.tool, req.account) || "predeterminada"}`),
    info(`${countText(chosen.length, "sesión", "sesiones")}, ${(size / MB).toFixed(1)} MB → ${req.out}`),
    { kind: req.withMemory ? "ok" : "info", text: req.withMemory ? "Incluye la memoria del proyecto." : "Sin memoria del proyecto." },
    { kind: req.withCheckpoints ? "ok" : "info", text: req.withCheckpoints ? "Incluye los checkpoints de /rewind." : "Sin checkpoints." },
    ...shareReview(req),
    ...chosen.filter((s) => s.running).map((s): Line => ({ kind: "warn", text: `«${s.title}» está abierta: se exporta su estado actual.` })),
  ];
  return [
    { kind: "review", lines: review },
    { kind: "confirm", question: info("¿Crear el paquete?"), danger: false },
    ...shareConfirm(req),
    { kind: "done", lines: [{ kind: "ok", text: `Paquete creado: ${req.out}` }] },
  ];
}

export function imported(dest: string): Session[] {
  return [
    { id: "9d8c7b6a-0000-4000-8000-0000000000a1", title: "Sesión importada: login OAuth", cwd: dest, size: 2_100_000, modTime: "2026-11-12T18:00:00Z", running: false },
    { id: "9d8c7b6a-0000-4000-8000-0000000000a2", title: "Sesión importada: tests de pagos", cwd: dest, size: 640_000, modTime: "2026-11-12T16:30:00Z", running: false },
  ];
}

function importReview(req: ImportReq, tool: string, dest: string): Line[] {
  return [
    info(`Paquete: ${req.path}`),
    info(`2 sesiones de ${tool}, creadas en ${PKG_CWD}`),
    info(`Destino: ${dest}`),
    req.noRewrite ? { kind: "warn", text: "No se reescriben las rutas dentro de las sesiones." } : info(`Rutas: ${PKG_CWD} → ${dest}`),
    { kind: req.withMemory ? "ok" : "info", text: req.withMemory ? "Se aplica la memoria del proyecto." : "Sin memoria del proyecto." },
    ...(req.force ? [{ kind: "danger", text: "Se reemplazará una sesión que ya existe y está abierta." } as Line] : []),
    ...(req.dryRun ? [info("Simulación: no se escribirá nada.")] : []),
  ];
}

function importOutcome(st: MockState, req: ImportReq, tool: string, dest: string): Step[] {
  if (req.path.includes("parcial")) {
    return [{ kind: "error", lines: [
      { kind: "ok", text: "«Sesión importada: login OAuth» importada." },
      { kind: "error", text: "«Sesión importada: tests de pagos» falló: permiso denegado al escribir el archivo." },
      { kind: "warn", text: "Respaldo de lo anterior en /home/mael/.local/state/copysse/respaldo/2026-11-14T10-22-05" },
    ] }];
  }
  const items = imported(dest);
  const key = st.sessionKey(tool, req.account);
  return [
    { kind: "effect", run: () => st.addSessions(key, items) },
    { kind: "done", lines: [{ kind: "ok", text: `${countText(items.length, "sesión importada", "sesiones importadas")} en ${dest}.` }],
      resume: items.map((s) => `cd ${dest} && ${tool} --resume ${s.id}`) },
  ];
}

export function importSteps(st: MockState, req: ImportReq): Step[] {
  if (!req.path.endsWith(".copysse")) throw { message: "El archivo no es un paquete .copysse." };
  const tool = req.tool || "claude";
  const fromPkg = !req.destCwd && req.path.includes("otro-equipo");
  const dest = req.destCwd || (fromPkg ? PKG_CWD : LOCAL_CWD);
  const steps: Step[] = [];
  if (fromPkg) {
    steps.push({ kind: "confirm", danger: true, question: { kind: "danger", text: `El destino viene del paquete: ${PKG_CWD}. ¿Escribir ahí?` } });
  }
  if (tool === "agy") {
    steps.push({ kind: "confirm", danger: true, question: { kind: "danger", text: "agy es experimental: la sesión podría no abrirse. ¿Continuar?" } });
  }
  steps.push({ kind: "review", lines: importReview(req, tool, dest) });
  if (req.dryRun) return [...steps, { kind: "done", lines: [info("Simulación terminada: no se escribió nada.")] }];
  const question: Line = req.force ? { kind: "danger", text: "¿Reemplazar la sesión abierta e importar?" } : info("¿Importar 2 sesiones?");
  steps.push({ kind: "confirm", danger: req.force, question }, { kind: "install" });
  return [...steps, ...importOutcome(st, req, tool, dest)];
}
