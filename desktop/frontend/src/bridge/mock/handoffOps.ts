// Guiones simulados de «Pasar el trabajo al servidor». Pistas para probar a mano: el copysse del servidor es antiguo hasta
// pulsar «Subir copysse»; «web» ya tiene un trabajo en marcha (pasarlo otra vez pide reemplazarlo, de peligro) y al traerlo
// de vuelta trae conflictos; «api» vuelve limpio. La conversación abierta ahora («Migrar el login») no se puede pasar.
import type { HandoffBackReq, HandoffEntry, HandoffPlan, HandoffReq } from "../handoffTypes";
import type { Line, Session } from "../types";
import type { Step } from "./runner";
import { attachFor, BACK_CONFLICTS, copysseCheck, failedPlan, GIT_ROOTS, handoffChecks, IGNORED, tmuxName } from "./handoffData";
import { info } from "./hubShared";
import type { MockState } from "./state";

const fail = (text: string): never => { throw { message: text }; };
const baseName = (dir: string) => dir.replace(/\/+$/, "").split("/").pop() || dir;
const rel = (root: string, path: string) => path.slice(root.length + 1);
const files = (n: number) => (n === 1 ? "1 archivo" : `${n} archivos`);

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
  const hasToken = st.tokens.has(`${req.tool}/${st.resolveAccount(req.tool, req.account)}`);
  if (req.auth === "token" && !hasToken) fail("esta cuenta no tiene llave de acceso guardada: créala en Llevar mi cuenta → Llave de acceso");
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
  if (req.snapshot === "git" && !git) fail("el proyecto no es un repositorio git: elige «El árbol entero»");
  const outside = req.files.find((f) => !f.startsWith(`${root}/`));
  if (outside) fail(`${outside}: tiene que estar dentro del proyecto ${root}`);
  const sent = req.files.map((f) => rel(root, f));
  const running = st.handoffs.some((h) => h.root === root && h.server === srv.name);
  const work = tmuxName(req.tool, baseName(root));
  const left = (IGNORED[root] ?? []).filter((f) => !sent.includes(f));
  const checks = handoffChecks({ copysse: st.copysse, git, tool: req.tool, work, busy: running ? (req.replace ? "replace" : "fail") : "", left });
  if (st.copysse !== "ok" || (running && !req.replace)) return failedPlan(checks, running, left);
  const auth = authOf(st, req);
  const snapshot = req.snapshot || (git ? "git" : "rsync");
  const workDir = `~/copysse-work/${baseName(root)}-4be2a1`;
  const warnings: Line[] = auth === "none" ? [{ kind: "warn", text: "la cuenta default del servidor no tiene sesión y no viaja ninguna llave: engánchate a la sesión del agente e inicia sesión allí" }] : [];
  return { ready: true, busy: running, needsCopysse: false, checks, ignored: left, project: baseName(root), root, tool: req.tool, chat: chat.id, title: chat.title,
    snapshot, changes: snapshot === "git" ? 3 : 0, files: sent, auth, remoteAccount: req.remoteAccount || "default", workDir, warnings,
    lines: previewLines(srv.name, srv.target, baseName(root), chat.title, snapshot, sent, auth, workDir) };
}

function previewLines(server: string, target: string, project: string, title: string, snapshot: string, sent: string[], auth: string, workDir: string): Line[] {
  const photo = snapshot === "git" ? "lo que no tiene commit (3 archivos; no los ignorados)" : "el árbol entero (sin .git ni los archivos con secretos)";
  return [
    info(`Pasar el trabajo a ${server} (${target}):`),
    info(`  Proyecto ${project}, con ${photo}`),
    info(`  La conversación «${title}»`),
    info(`  Allí: ${workDir}, cuenta default`),
    ...(sent.length ? [{ kind: "danger" as const, text: `! Se llevan también (suelen tener secretos): ${sent.join(", ")}` }] : []),
    auth === "token" ? { kind: "danger", text: "  Va tu llave de acceso: quedará en el servidor (0600) hasta que vuelvas, y entonces se borra." }
      : info("  No va ninguna cuenta: se usa la sesión que tenga la cuenta del servidor."),
  ];
}

function asks(plan: HandoffPlan, server: string): Step[] {
  const token = plan.auth === "token" ? ", y tu llave de acceso" : "";
  const out: Step[] = [{ kind: "confirm", danger: false, question: info(`¿Pasar el trabajo a ${server}? Mientras dure, el código, la conversación${token} estarán en claro en el servidor; al traerlo de vuelta se borran de allí.`) }];
  if (plan.files.length) out.push({ kind: "confirm", danger: true, question: { kind: "danger", text: `Se llevan también ${plan.files.length === 1 ? "1 archivo ignorado" : `${plan.files.length} archivos ignorados`}, que suelen tener secretos (claves, contraseñas): quedarán en el servidor (0600) hasta que vuelvas. ¿Seguir?` } });
  if (plan.busy) out.push({ kind: "confirm", danger: true, question: { kind: "danger", text: "Ya hay un traspaso de este proyecto en el servidor: se cierra su agente y se borra su carpeta de trabajo, con lo que no hayas traído de vuelta. ¿Reemplazarlo?" } });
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
    changes: 0, chatSize: 0, auth: plan.auth, snapshot: plan.snapshot, ...attachFor(tmux), returned: false, error: "" };
  const add = () => { st.handoffs = [...st.handoffs.filter((h) => h.root !== plan.root), entry]; };
  return [
    { kind: "review", lines: plan.lines },
    ...asks(plan, srv.name),
    { kind: "install" },
    { kind: "effect", run: add },
    { kind: "done", lines: [{ kind: "ok", text: `✓ El trabajo sigue en ${srv.name} (traspaso ${id}).` }, info(`  Carpeta allí: /home/copysse/copysse-work/${plan.project}-4be2a1`),
      info(`  Para verlo: ${entry.attach}`), info("  Para traerlo de vuelta: Inicio → En el servidor → Traer de vuelta")],
    handoff: { id, server: srv.name, project: plan.project, title: plan.title, workDir: `/home/copysse/copysse-work/${plan.project}-4be2a1`, auth: plan.auth,
      attach: entry.attach, attachArgv: entry.attachArgv } },
  ];
}

function backLines(h: HandoffEntry, conflicts: string[]): Line[] {
  return [{ kind: "ok", text: `✓ De vuelta: ${files(h.changes)} (sin commit; revísalos con git status).` },
    info(`  Historia del servidor en la rama copysse/vuelta-${h.id}; lo de aquí antes de volver, en refs/copysse/antes-de-volver/${h.id}`),
    ...conflicts.map((c): Line => ({ kind: "warn", text: `! Conflicto: ${c}` })), { kind: "ok", text: "✓ Conversación traída." },
    { kind: "ok", text: "✓ Servidor limpio: sin carpeta de trabajo, sin conversación y sin llave." }];
}

export function handoffBackSteps(st: MockState, req: HandoffBackReq): Step[] {
  const h = st.handoffs.find((x) => x.id === req.id) ?? fail(`no hay ningún traspaso en marcha con el id ${req.id}`);
  if (h.state === "running" && !req.stop) {
    return [{ kind: "error", lines: [{ kind: "error", text: "El agente sigue trabajando en el servidor: espera a que termine su respuesta y ciérralo (Copiar comando para verlo), o marca «Cerrar el agente si sigue trabajando»" }] }];
  }
  const conflicts = BACK_CONFLICTS[h.root] ?? [];
  const clean = !req.keepRemote;
  return [
    { kind: "review", lines: [info(`Traer de vuelta el trabajo de ${h.server} (traspaso ${h.id}):`),
      info(`  Se traen ${h.changes === 1 ? "1 cambio" : `${h.changes} cambios`} y la conversación «${h.title}». Lo que cambiaste aquí se conserva; si los dos tocasteis lo mismo, se marca para que elijas.`),
      clean ? info("  Después se borran del servidor la carpeta de trabajo, la conversación y la llave.") : { kind: "warn", text: "! El servidor se queda como está." }] },
    { kind: "confirm", danger: false, question: info(`¿Traer de vuelta el trabajo de ${h.server} (${h.changes} cambios y la conversación)? Lo que cambiaste aquí se conserva.`) },
    { kind: "install" },
    { kind: "effect", run: () => { st.handoffs = st.handoffs.filter((x) => x.id !== h.id); } },
    { kind: "done", lines: backLines(h, conflicts), back: { id: h.id, server: h.server, project: h.project, root: h.root, snapshot: h.snapshot, applied: h.changes,
      conflicts, branch: `copysse/vuelta-${h.id}`, backup: `refs/copysse/antes-de-volver/${h.id}`, chat: "replaced", forkId: "", cleaned: clean } },
  ];
}

export function installCopysseSteps(st: MockState, server: string): Step[] {
  const srv = st.server(server);
  if (st.copysse === "ok") return [{ kind: "done", lines: [{ kind: "ok", text: "✓ copysse ya está al día en el servidor." }] }];
  const install = () => {
    st.copysse = "ok";
    st.serverChecks[srv.name] = (st.serverChecks[srv.name] ?? []).map((c) => (c.id.startsWith("srv-copysse") ? { ...copysseCheck("ok"), id: c.id } : c));
  };
  return [
    { kind: "confirm", danger: false, question: info(`copysse no está en ${srv.name}: ¿subir este copysse (linux/amd64, 1.4.0) a ~/.local/bin/copysse del servidor?`) },
    { kind: "effect", run: install },
    { kind: "done", lines: [{ kind: "ok", text: "✓ copysse subido al servidor: /home/copysse/.local/bin/copysse" }] },
  ];
}
