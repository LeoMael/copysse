// Guion simulado de «Usar en el servidor». Pista: «frase incorrecta» no abre algo suelto.
import type { HandoffEntry, ServerRunReq } from "../handoffTypes";
import { attachFor, tmuxName } from "./handoffData";
import { info } from "./hubShared";
import type { Step } from "./runner";
import { WRONG_PHRASE } from "./spacesState";
import type { MockState } from "./state";

const fail = (text: string): never => { throw { message: text }; };

/** Qué conversación es: la de un workspace (herramienta:id) o algo suelto. */
function pick(st: MockState, req: ServerRunReq, secret: string): { tool: string; id: string; title: string; project: string } {
  if (req.chat.startsWith("l-")) {
    const x = st.ws.loose.find((l) => l.id === req.chat) ?? fail("eso ya no está en el servidor");
    if (x.mode === "passphrase" && (!secret || secret === WRONG_PHRASE)) fail("la frase no abre eso");
    return { tool: x.tool ?? "claude", id: "7f3c0000", title: x.title || x.label, project: "suelto" };
  }
  const [tool, id] = req.chat.split(":") as [string, string];
  const c = st.chatsOf("", req.space).find((h) => h.tool === tool && h.id === id) ?? fail("no hay ninguna conversación con ese id guardada en el servidor");
  return { tool, id, title: c.title, project: c.project };
}

export function serverRunSteps(st: MockState, req: ServerRunReq, secret: string): Step[] {
  if (!req.noProject && !req.project) fail("elige la carpeta del proyecto o úsala sin proyecto");
  const srv = st.server(req.server);
  const c = pick(st, req, secret);
  const name = c.project || "chat";
  const id = "h-run-20261224-1030-cd34";
  const workDir = `/home/copysse/copysse-work/${name}-9c1d2e`;
  const entry: HandoffEntry = { id, server: srv.name, project: name, root: req.noProject ? `~/copysse-work/${name}-9c1d2e` : req.project, tool: c.tool, chat: c.id, title: c.title,
    state: "running", stateLabel: "en marcha desde hace 0 min · 0 archivos cambiados", exitCode: -1, startedAt: new Date().toISOString(), lastActivity: "",
    changes: 0, chatSize: 0, auth: "none", snapshot: "rsync", ...attachFor(tmuxName(c.tool, name)), returned: false, kept: false, error: "" };
  const back = req.space ? `al traerla de vuelta se guarda en el workspace ${req.space} y se borra de allí` : "al traerla de vuelta se borra de allí";
  return [
    { kind: "review", lines: [info(`Usar en ${srv.name} (${srv.target}) una conversación guardada${req.space ? ` (${req.space})` : " (suelta)"}:`),
      info(req.noProject ? "  Sin proyecto: trabaja en una carpeta propia" : `  Proyecto ${name} (${req.project})`), info(`  La conversación «${c.title}»`)] },
    { kind: "confirm", id: "server_run", danger: false, question: info(`¿Usar esta conversación en ${srv.name}? Mientras trabaja, la conversación y ${req.noProject ? "lo que haga el agente" : "el código"} estarán en claro en el servidor; ${back}.`) },
    { kind: "install" },
    { kind: "effect", run: () => { st.handoffs = [...st.handoffs.filter((h) => h.id !== id), entry]; } },
    { kind: "done", lines: [{ kind: "ok", text: `✓ El trabajo sigue en ${srv.name} (traspaso ${id}).` }, info(`  Para verlo: ${entry.attach}`)],
      handoff: { id, server: srv.name, project: name, title: c.title, workDir, auth: "none", attach: entry.attach, attachArgv: entry.attachArgv } },
  ];
}
