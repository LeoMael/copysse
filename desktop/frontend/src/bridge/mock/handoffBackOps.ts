// Guion simulado de «Traer de vuelta el trabajo». Pistas para probar a mano: «web» trae conflictos, archivos que se quedan en
// la rama de vuelta (held) y un aviso; «movil» vuelve limpio pero su memoria trae algo nuevo (se pregunta aparte, y «No»
// trae lo demás). Con «Dejar la carpeta de trabajo en el servidor», el trabajo sigue en Inicio como «ya traído» (kept).
import type { HandoffBackReq, HandoffEntry, HandoffMemory, HandoffReturn } from "../handoffTypes";
import type { Line } from "../types";
import { BACK_CONFLICTS, BACK_HELD, BACK_MEMORY, WEB_ROOT } from "./handoffData";
import { info } from "./hubShared";
import type { Step } from "./runner";
import type { MockState } from "./state";

const fail = (text: string): never => { throw { message: text }; };
const count = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;
/** Avisos de la vuelta (en «web», el agente empezó allí otras conversaciones que se borran con la carpeta). */
const BACK_WARNINGS: Record<string, Line[]> = { [WEB_ROOT]: [{ kind: "warn", text: "! en la carpeta de trabajo de vps había 2 conversaciones más (empezadas allí, p. ej. tras /clear): se borraron con ella y no vuelven" }] };

/** El plan, como lo dibuja el motor sin pistas de la terminal (present.HandoffBackPreviewWith). */
function reviewLines(h: HandoffEntry, req: HandoffBackReq): Line[] {
  const out: Line[] = [info(`Traer de vuelta el trabajo de ${h.server} (traspaso ${h.id}):`),
    info(`  Se traen ${count(h.changes, "cambio", "cambios")} y la conversación «${h.title}». Lo que cambiaste aquí se conserva; si los dos tocasteis lo mismo, se marca para que elijas.`)];
  if (h.kept) out.push(info("  Ya lo trajiste antes: se trae lo que haya cambiado allí desde entonces."));
  if (req.keepRemote) return [...out, { kind: "warn", text: "! El servidor se queda como está: la carpeta de trabajo y la conversación siguen allí. Tráelo de vuelta otra vez para limpiarlo." }];
  if (!req.keepAuth) return [...out, info("  Después se borran del servidor la carpeta de trabajo, la conversación y la llave.")];
  return [...out, info("  Después se borran del servidor la carpeta de trabajo y la conversación."),
    { kind: "danger", text: "! Tu llave de acceso se queda instalada en la cuenta default del servidor (dura un año): quien entre en esa cuenta podrá usarla hasta que la quites allí." }];
}

function asks(h: HandoffEntry, req: HandoffBackReq): Step[] {
  const out: Step[] = [{ kind: "confirm", id: "handoff_back", danger: false,
    question: info(`¿Traer de vuelta el trabajo de ${h.server} (${count(h.changes, "cambio", "cambios")} y la conversación)? Lo que cambiaste aquí se conserva.`) }];
  if (req.keepAuth && !req.keepRemote) {
    out.push({ kind: "confirm", id: "keep_auth", danger: true, question: { kind: "danger", text: `Tu llave de acceso, que dura un año, se quedará instalada en la cuenta default de ${h.server}: quien entre en esa cuenta podrá usarla hasta que la quites de esa cuenta en el servidor. ¿Dejarla?` } });
  }
  return out;
}

function memoryQuestion(m: HandoffMemory): Line {
  return { kind: "danger", text: `La memoria del proyecto cambió en el servidor (${count(m.lines, "línea nueva", "líneas nuevas")} y ${count(m.files.length, "archivo nuevo", "archivos nuevos")} (${m.files.join(", ")})). Se cargará en todas tus conversaciones de este proyecto aquí: si el agente leyó allí algo malicioso, podría traer instrucciones. ¿Traerla? (si no, vuelve todo lo demás)` };
}

/** Cómo quedó el servidor, como lo dibuja el motor (present.handoffCleanLines sin pistas de la terminal). */
function cleanLines(back: HandoffReturn): Line[] {
  if (back.kept) return [{ kind: "warn", text: "! El servidor se quedó como estaba: el trabajo sigue en Servidor → Sesiones; tráelo de vuelta otra vez para traer lo nuevo y limpiarlo." }];
  if (back.keepAuth) {
    return [{ kind: "ok", text: "✓ Servidor limpio: sin carpeta de trabajo ni conversación." },
      { kind: "warn", text: "! Tu llave sigue instalada en la cuenta default del servidor: quien entre en esa cuenta puede usarla hasta que la quites de ella en el servidor." }];
  }
  return [{ kind: "ok", text: "✓ Servidor limpio: sin carpeta de trabajo, sin conversación y sin llave." }];
}

/** El resultado, como lo dibuja el motor (present.HandoffBackResultWith). */
function resultLines(back: HandoffReturn): Line[] {
  const review = back.snapshot === "git" ? `; revísalos con git diff copysse/antes-de-volver/${back.id}/1 copysse/escrito/${back.id}/1` : "";
  return [{ kind: "ok", text: `✓ De vuelta: ${count(back.applied, "archivo", "archivos")} (sin commit${review}).` },
    ...(back.held.length ? [{ kind: "warn" as const, text: `! No se escribieron aquí (ignorados aquí, .gitignore, con secretos, enlaces, detrás de un enlace o submódulos; solo están en la rama ${back.branch}): ${back.held.join(", ")}` }] : []),
    info(`  Historia del servidor en la rama ${back.branch}; lo de aquí antes de volver, en ${back.backup}`),
    ...back.conflicts.map((c): Line => ({ kind: "warn", text: `! Conflicto: ${c}` })), { kind: "ok", text: "✓ Conversación traída." },
    ...(back.memory === "installed" ? [{ kind: "warn" as const, text: "! Se trajo la memoria nueva del proyecto: revísala." }] : []),
    ...(back.memory === "skipped" ? [info("  La memoria nueva del servidor no se trajo.")] : []),
    ...cleanLines(back), ...back.warnings];
}

function returnOf(h: HandoffEntry, req: HandoffBackReq, memory: HandoffReturn["memory"]): HandoffReturn {
  const kept = req.keepRemote;
  return { id: h.id, server: h.server, project: h.project, root: h.root, snapshot: h.snapshot, applied: h.changes, conflicts: BACK_CONFLICTS[h.root] ?? [],
    branch: `copysse/vuelta-${h.id}`, backup: `refs/copysse/antes-de-volver/${h.id}/1`, written: `refs/copysse/escrito/${h.id}/1`, chat: "replaced", savedSpace: h.id.startsWith("h-run") ? "personal" : "", savedRev: h.id.startsWith("h-run") ? 4 : 0,
    forkId: "", cleaned: !kept, held: BACK_HELD[h.root] ?? [], heldDir: "", sensitiveRef: "", kept, keepAuth: !kept && req.keepAuth, memory, warnings: kept ? [] : BACK_WARNINGS[h.root] ?? [] };
}

/** Escribir lo traído y dejar el servidor (o, con keepRemote, el trabajo guardado como ya traído). */
function finish(st: MockState, h: HandoffEntry, req: HandoffBackReq, memory: HandoffReturn["memory"]): Step[] {
  const back = returnOf(h, req, memory);
  const apply = () => {
    st.handoffs = req.keepRemote ? st.handoffs.map((x) => (x.id === h.id ? { ...x, kept: true, changes: 0 } : x)) : st.handoffs.filter((x) => x.id !== h.id);
  };
  return [{ kind: "install" }, { kind: "effect", run: apply }, { kind: "done", lines: resultLines(back), back }];
}

export function handoffBackSteps(st: MockState, req: HandoffBackReq): Step[] {
  const h = st.handoffs.find((x) => x.id === req.id) ?? fail(`no hay ningún traspaso en marcha con el id ${req.id}. Ve a Servidor → Sesiones.`);
  if (h.state === "running" && !req.stop) {
    return [{ kind: "error", lines: [{ kind: "error", text: "El agente sigue trabajando en el servidor: espera a que termine su respuesta y ciérralo (Copiar comando para verlo), o marca «Cerrar el agente si sigue trabajando»" }] }];
  }
  const memory = h.kept ? undefined : BACK_MEMORY[h.root];
  const head: Step[] = [{ kind: "review", lines: reviewLines(h, req) }, ...asks(h, req)];
  if (!memory) return [...head, ...finish(st, h, req, "")];
  return [...head, { kind: "ask", id: "memory", danger: true, memory, question: memoryQuestion(memory),
    then: (yes) => finish(st, h, req, yes ? "installed" : "skipped") }];
}
