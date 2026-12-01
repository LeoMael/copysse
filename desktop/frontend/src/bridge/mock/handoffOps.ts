// Guiones simulados de «Pasar el trabajo al servidor». Pistas para probar a mano: el copysse del servidor es antiguo hasta
// pulsar «Subir copysse»; «web» ya tiene un trabajo en marcha (pasarlo otra vez pide reemplazarlo, de peligro) y al traerlo
// de vuelta trae conflictos; «api» vuelve limpio. La conversación abierta ahora («Migrar el login») no se puede pasar. Traer
// de vuelta, en handoffBackOps.ts.
import type { HandoffEntry, HandoffPlan, HandoffReq } from "../handoffTypes";
import type { Line, Session } from "../types";
import type { Step } from "./runner";
import { attachFor, copysseCheck, failedPlan, GIT_ROOTS, handoffChecks, IGNORED, sharedWarning, tmuxName } from "./handoffData";
import { info } from "./hubShared";
import type { MockState } from "./state";

const fail = (text: string): never => { throw { message: text }; };
const baseName = (dir: string) => dir.replace(/\/+$/, "").split("/").pop() || dir;
const rel = (root: string, path: string) => path.slice(root.length + 1);

function chatOf(st: MockState, req: HandoffReq): Session {
  const inProject = (st.sessions[st.sessionKey(req.tool, req.account)] ?? [])
    .filter((s) => s.cwd === req.project || s.cwd.startsWith(`${req.project}/`))
    .sort((a, b) => b.modTime.localeCompare(a.modTime));
  const s = req.chat ? inProject.find((x) => x.id === req.chat) : inProject[0];
  if (!s) fail("no hay ninguna conversación en este proyecto que pasar (elige una)");
  if (s!.running) fail("la conversación está abierta: cierra la herramienta en este equipo cuando termine su respuesta y vuelve a intentarlo");
  return s!;
}

function authOf(st: MockState, req: HandoffReq): "none" | "token" {
  const account = st.resolveAccount(req.tool, req.account);
  const hasToken = st.tokens.has(`${req.tool}/${account}`);
  if (req.auth === "token" && !hasToken) fail(`la cuenta ${account} no tiene llave de acceso guardada. Ve a Llevar → Cuenta → Llave de acceso, o elige «Iniciaré sesión yo allí» en «Tu cuenta allí».`);
  if (req.auth === "none") return "none";
  return hasToken ? "token" : "none";
}

/** Lo que haría StartHandoff con req (handoff --dry-run). Lanza los errores que rechazan la promesa. */
export function handoffPlan(st: MockState, req: HandoffReq): HandoffPlan {
  if (!req.project.trim()) fail("elige la carpeta del proyecto");
  const srv = st.server(req.server);
  const root = req.project.replace(/\/+$/, "");
  const chat = chatOf(st, req);
  const git = GIT_ROOTS.includes(root);
  if (req.snapshot === "git" && !git) fail("el proyecto no es un repositorio git");
  const snapshot = req.snapshot || (git ? "git" : "rsync");
  if (req.history && snapshot !== "git") fail("la historia de la rama solo viaja con la foto git");
  const outside = req.files.find((f) => !f.startsWith(`${root}/`));
  if (outside) fail(`${outside} tiene que estar dentro del proyecto ${root}`);
  const sent = req.files.map((f) => rel(root, f));
  const running = st.handoffs.some((h) => h.root === root && h.server === srv.name);
  const work = tmuxName(req.tool, baseName(root));
  const left = (IGNORED[root] ?? []).filter((f) => !sent.includes(f));
  const user = st.serverUsers[srv.name] ?? "dedicated";
  const checks = handoffChecks({ copysse: st.copysse, git, tool: req.tool, work, busy: running ? (req.replace ? "replace" : "fail") : "", left,
    target: srv.target, sudo: user === "sudo" });
  if (st.copysse !== "ok" || (running && !req.replace)) return failedPlan(checks, running, left);
  const auth = authOf(st, req);
  const history = snapshot === "git" && req.history;
  const workDir = `~/copysse-work/${baseName(root)}-4be2a1`;
  const warnings: Line[] = auth === "none" ? [{ kind: "warn", text: "la cuenta default del servidor no tiene sesión y no viaja ninguna llave: engánchate a la sesión del agente e inicia sesión allí" }] : [];
  const sharedUser = user !== "dedicated";
  if (sharedUser) warnings.push(sharedWarning(srv.target));
  return { ready: true, busy: running, needsCopysse: false, checks, ignored: left, project: baseName(root), root, tool: req.tool, chat: chat.id, title: chat.title,
    snapshot, history, sharedUser, changes: snapshot === "git" ? 3 : 0, files: sent, auth, remoteAccount: req.remoteAccount || "default", workDir, warnings,
    lines: previewLines(srv.name, srv.target, baseName(root), chat.title, photoText(snapshot, history), sent, auth, workDir, warnings) };
}

/** Qué lleva la foto, como lo dice el motor (present/handoff.go). */
function photoText(snapshot: string, history: boolean): string {
  if (snapshot === "rsync") return "el árbol entero (sin .git, lo ignorado ni los archivos que suelen llevar secretos: .env, llaves, credenciales…)";
  return `${history ? "la historia de la rama" : "el estado actual sin historia"} y lo que no tiene commit (3 archivos; no los ignorados)`;
}

function previewLines(server: string, target: string, project: string, title: string, photo: string, sent: string[], auth: string, workDir: string, warnings: Line[]): Line[] {
  return [
    info(`Pasar el trabajo a ${server} (${target}):`),
    info(`  Proyecto ${project}, con ${photo}`),
    info(`  La conversación «${title}»`),
    info(`  Allí: ${workDir}, cuenta default`),
    ...(sent.length ? [{ kind: "danger" as const, text: `! Se llevan también (suelen tener secretos): ${sent.join(", ")}` }] : []),
    auth === "token" ? { kind: "danger", text: "  Va tu llave de acceso: quedará en el servidor (0600) hasta que vuelvas, y entonces se borra." }
      : info("  No va ninguna cuenta: se usa la sesión que tenga la cuenta del servidor."),
    ...warnings,
  ];
}

function asks(plan: HandoffPlan, server: string, target: string): Step[] {
  const token = plan.auth === "token" ? " y tu llave de acceso" : "";
  const out: Step[] = [{ kind: "confirm", id: "handoff", danger: false, question: info(`¿Pasar el trabajo a ${server}? Mientras dure, el código, la conversación${token} estarán en claro en el servidor; al traerlo de vuelta se borran de allí.`) }];
  if (plan.sharedUser) out.push({ kind: "confirm", id: "handoff_shared_user", danger: false, question: info(`El agente correrá en ${server} (${target}) con un usuario que no es dedicado, y podrá leer todo lo de este usuario (llaves, otros proyectos). ¿Seguir?`) });
  if (plan.auth === "token") out.push({ kind: "confirm", id: "handoff_token", danger: true, question: { kind: "danger", text: `Va tu llave de acceso, que dura un año, para que el agente siga con tu cuenta en ${server}. Mientras dure, cualquier programa que el agente ejecute allí (pruebas, dependencias) puede leerla; al volver se borra. ¿Mandarla?` } });
  if (plan.files.length) out.push({ kind: "confirm", id: "with_file", danger: true, question: { kind: "danger", text: `Se llevan también ${plan.files.length === 1 ? "1 archivo ignorado" : `${plan.files.length} archivos ignorados`}, que suelen tener secretos (claves, contraseñas): quedarán en el servidor (0600) hasta que vuelvas. ¿Seguir?` } });
  if (plan.busy) out.push({ kind: "confirm", id: "replace", danger: true, question: { kind: "danger", text: "Ya hay un traspaso de este proyecto en el servidor: se cierra su agente y se borra su carpeta de trabajo, con lo que no hayas traído de vuelta. ¿Reemplazarlo?" } });
  return out;
}

export function handoffSteps(st: MockState, req: HandoffReq): Step[] {
  let plan: HandoffPlan;
  try { plan = handoffPlan(st, req); } catch (e) { return [{ kind: "error", lines: [{ kind: "error", text: (e as { message: string }).message }] }]; }
  const srv = st.server(req.server);
  if (!plan.ready) {
    const first = plan.checks.find((c) => c.level === "error")!;
    return [{ kind: "error", lines: [{ kind: "error", text: `Al servidor le falta algo para seguir el trabajo: ${first.title}` }] }];
  }
  const id = "h-20261126-1030-ab12";
  const tmux = tmuxName(req.tool, plan.project);
  const entry: HandoffEntry = { id, server: srv.name, project: plan.project, root: plan.root, tool: req.tool, chat: plan.chat, title: plan.title,
    state: "running", stateLabel: "en marcha desde hace 0 min · 0 archivos cambiados", exitCode: -1, startedAt: new Date().toISOString(), lastActivity: "",
    changes: 0, chatSize: 0, auth: plan.auth, snapshot: plan.snapshot, ...attachFor(tmux), returned: false, kept: false, error: "" };
  const add = () => { st.handoffs = [...st.handoffs.filter((h) => h.root !== plan.root), entry]; };
  return [
    { kind: "review", lines: plan.lines },
    ...asks(plan, srv.name, srv.target),
    { kind: "install" },
    { kind: "effect", run: add },
    { kind: "done", lines: [{ kind: "ok", text: `✓ El trabajo sigue en ${srv.name} (traspaso ${id}).` }, info(`  Carpeta allí: /home/copysse/copysse-work/${plan.project}-4be2a1`),
      info(`  Para verlo: ${entry.attach}`), info("  Para traerlo de vuelta: Servidor → Sesiones → Traer de vuelta")],
    handoff: { id, server: srv.name, project: plan.project, title: plan.title, workDir: `/home/copysse/copysse-work/${plan.project}-4be2a1`, auth: plan.auth,
      attach: entry.attach, attachArgv: entry.attachArgv } },
  ];
}

export function installCopysseSteps(st: MockState, server: string): Step[] {
  const srv = st.server(server);
  if (st.copysse === "ok" && !st.manage.sessionsMissing) return [{ kind: "done", lines: [{ kind: "ok", text: "✓ copysse ya está al día en el servidor." }] }];
  const install = () => {
    st.copysse = "ok";
    st.manage.sessionsMissing = "";
    st.serverChecks[srv.name] = (st.serverChecks[srv.name] ?? []).map((c) => (c.id.startsWith("srv-copysse") ? { ...copysseCheck("ok"), id: c.id } : c));
  };
  return [
    { kind: "confirm", id: "install_copysse", danger: false, question: info(`copysse no está en ${srv.name}: ¿subir este copysse (linux/amd64, 1.4.0) a ~/.local/bin/copysse del servidor?`) },
    { kind: "effect", run: install },
    { kind: "done", lines: [{ kind: "ok", text: "✓ copysse subido al servidor: /home/copysse/.local/bin/copysse" }] },
  ];
}
