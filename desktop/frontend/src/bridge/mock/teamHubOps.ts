// Guiones simulados de subir a un grupo: la vista previa con los posibles secretos (solo el tipo y el recuento,
// nunca el valor), el consentimiento que falta y las confirmaciones de peligro team_new y team_memory.
import type { HubChat, PushReq } from "../serverTypes";
import type { PreviewChat, PushPreview } from "../teamTypes";
import type { Line } from "../types";
import { count, info, pick, PUSHABLE, settle, spaceHead } from "./hubShared";
import type { Step } from "./runner";
import type { MockState } from "./state";

const danger = (text: string): Line => ({ kind: "danger", text });
const MODIFIED = "2026-11-25T18:20:00Z";

/** Lo que dice el detector de posibles secretos de cada conversación (con la memoria, algo más). */
const DETAIL: Record<string, { firstPrompt: string; secrets: [string, string]; lines: [number, number] }> = {
  "7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6": { firstPrompt: "Pasa el login a OAuth; el cliente está en .env con OAUTH_CLIENT_KEY=[posible secreto]",
    secrets: ["2 asignación *_TOKEN= o *_KEY=, 1 lectura de un .env", "2 asignación *_TOKEN= o *_KEY=, 1 lectura de un .env, 1 token de GitHub (ghp_)"],
    lines: [3, 4] },
};

function previewOf(c: HubChat, withMemory: boolean): PreviewChat {
  const d = DETAIL[c.id];
  const i = withMemory ? 1 : 0;
  return { ...c, modified: MODIFIED, firstPrompt: d?.firstPrompt ?? `Empieza con ${c.title.toLowerCase()}`, secrets: d?.secrets[i] ?? "",
    secretLines: d?.lines[i] ?? 0, scrubbed: withMemory ? "1 dato de tu cuenta" : "2 registros con tus instrucciones o la memoria, 1 dato de tu cuenta",
    unchecked: false, keptMemory: withMemory ? 2 : 0 };
}

function shareWarnings(team: string, chats: PreviewChat[]): Line[] {
  const out = [danger(`! Las personas del grupo podrán leer las conversaciones completas, incluidas las salidas de comandos y los archivos que el agente leyó. Las conversaciones llevan rutas de este equipo (como /home/mael/proyectos/api); tus instrucciones del agente, la memoria del proyecto y los datos de tu cuenta (email e identificadores) se tapan en los registros. El grupo ${team} las verá.`)];
  const withSecrets = chats.filter((c) => c.secretLines > 0);
  const total = withSecrets.reduce((n, c) => n + c.secretLines, 0);
  if (total > 0) out.push(danger(`! ${total} líneas con posibles secretos en ${count(withSecrets.length)} (arriba, el tipo de cada uno; nunca se muestra el valor): revísalas antes de subirlas al grupo`));
  return out;
}

const noConsent = (team: string) => `Falta tu consentimiento para compartir conversaciones con el grupo ${team}: ve a Servidor → Grupos → Dar mi consentimiento`;

/** HubPushPreview: lo que subiría StartPush al grupo, sin subir nada. */
export function pushPreview(st: MockState, req: PushReq): PushPreview {
  const team = st.team(req.team);
  if (!team.consent) throw { message: noConsent(req.team) };
  const all = st.chatsOf(req.team).filter((c) => !req.tool || c.tool === req.tool);
  const chats = pick(st, req.team, req.tool, req.ids, PUSHABLE).map((c) => previewOf(c, req.withMemory));
  return { server: team.server, team: req.team, chats, behind: all.filter((c) => c.status === "server_newer").length,
    unchanged: all.filter((c) => c.status === "up_to_date").length, withMemory: req.withMemory,
    notes: [info(`  Lo leerán: ${team.members.join(", ") || "nadie todavía"} (los miembros declarados hoy); quien entre después en el grupo también podrá leerlo.`), memoryLine(req.withMemory)],
    warnings: shareWarnings(req.team, chats) };
}

function previewLines(c: PreviewChat): Line[] {
  const out = [info(`  ${c.tool}  «${c.title}»  ${c.statusLabel}`), info(`      modificada 2026-11-25 19:20 · empieza: «${c.firstPrompt}»`)];
  return c.secrets ? [...out, danger(`      ! posibles secretos: ${c.secrets}`)] : out;
}

const memoryLine = (withMemory: boolean): Line => (withMemory
  ? danger("! Van también tus instrucciones del agente y la memoria de cada proyecto: el grupo podrá leerlas.")
  : info("  Tus instrucciones del agente (CLAUDE.md, AGENTS.md), la memoria del proyecto y los datos de tu cuenta se tapan en los registros (en cada conversación, cuántos), y la carpeta de memoria no se sube. Tampoco van credenciales ni extensiones."));

function teamAsks(req: PushReq, chosen: HubChat[]): Step[] {
  const fresh = chosen.filter((c) => c.status === "local_only").length;
  const out: Step[] = [];
  if (fresh > 0 && req.ids.length === 0) {
    out.push({ kind: "confirm", danger: true, question: danger(`${count(fresh)} aún no ${fresh === 1 ? "está" : "están"} en el grupo ${req.team} y se compartirán ahora con todas sus personas (arriba, cuáles). Para subir solo algunas, elígelas una a una. ¿Compartirlas?`) });
  }
  if (req.withMemory) {
    out.push({ kind: "confirm", danger: true, question: danger(`Se suben también tus instrucciones del agente (CLAUDE.md, AGENTS.md) y la memoria de cada proyecto, que son tuyas: todas las personas del grupo ${req.team} podrán leerlas. ¿Subirlas?`) });
  }
  return out;
}

export function teamPushSteps(st: MockState, req: PushReq): Step[] {
  const team = st.team(req.team);
  if (!team.consent) return [{ kind: "error", lines: [{ kind: "error", text: noConsent(req.team) }] }];
  const srv = st.server(req.server || team.server);
  const chosen = pick(st, req.team, req.tool, req.ids, PUSHABLE);
  const head = spaceHead(srv.name, srv.target, req.team);
  if (chosen.length === 0) return [{ kind: "review", lines: [head, { kind: "ok", text: "No hay nada que subir: todo está al día." }] }, { kind: "done", lines: [] }];
  const pv = pushPreview(st, req);
  return [
    { kind: "review", lines: [head, info("Se subirán al grupo (cifradas; el servidor no puede leerlas, las personas del grupo sí):"),
      ...pv.chats.flatMap(previewLines), memoryLine(req.withMemory), ...pv.warnings] },
    { kind: "confirm", danger: false, question: info(`¿Subir ${count(chosen.length)} a ${srv.name}?`) },
    ...teamAsks(req, chosen),
    { kind: "effect", run: () => { settle(st, req.team, chosen); team.chats = st.chatsOf(req.team).filter((c) => c.status !== "local_only").length; } },
    { kind: "done", lines: chosen.map((c) => ({ kind: "ok", text: `✓ Subida ${c.id.slice(0, 8)} «${c.title}» al grupo ${req.team}` })) },
  ];
}
