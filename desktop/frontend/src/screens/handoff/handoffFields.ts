// «Pasar el trabajo al servidor» sin React (se prueba aparte): lo elegido, los proyectos y conversaciones de la cuenta y la
// petición que se manda. Sin secretos: la llave la lee el backend.
import type { HandoffAuth, HandoffPlan, HandoffReq, HandoffSnapshot } from "../../bridge/handoffTypes";
import type { Session } from "../../bridge/types";

export interface HandoffForm {
  /** La carpeta del proyecto ("" = la de la conversación más reciente). */
  project: string;
  /** La conversación ("" = la más reciente que no esté abierta). */
  chat: string;
  /** "" = tu servidor de por defecto. */
  server: string;
  snapshot: HandoffSnapshot;
  /** Con git, llevar también la historia de la rama (apagado: solo el estado de ahora). */
  history: boolean;
  auth: HandoffAuth;
  /** La cuenta del servidor ("" = la principal). */
  remoteAccount: string;
  /** Archivos ignorados que se llevan también (rutas de este equipo). */
  files: string[];
  /** Reemplazar el trabajo del mismo proyecto que sigue allí. */
  replace: boolean;
}

export const EMPTY_HANDOFF: HandoffForm = { project: "", chat: "", server: "", snapshot: "", history: false, auth: "auto", remoteAccount: "", files: [], replace: false };

export interface RecentProject {
  dir: string;
  /** Cuántas conversaciones de la cuenta hay en él. */
  count: number;
}

const byNewest = (a: Session, b: Session) => b.modTime.localeCompare(a.modTime);

/** Está en la carpeta o dentro de ella. */
export function inside(dir: string, path: string): boolean {
  const d = dir.replace(/[/\\]+$/, "");
  return path === d || path.startsWith(`${d}/`) || path.startsWith(`${d}\\`);
}

/** La ruta relativa a la carpeta (con /), o "" si está fuera. */
export function relativeTo(dir: string, path: string): string {
  const d = dir.replace(/[/\\]+$/, "");
  return inside(d, path) && path !== d ? path.slice(d.length + 1).replace(/\\/g, "/") : "";
}

/** Las carpetas de las conversaciones de la cuenta, la más reciente primero. */
export function recentProjects(sessions: Session[], limit = 4): RecentProject[] {
  const seen = new Map<string, number>();
  for (const s of [...sessions].sort(byNewest)) seen.set(s.cwd, (seen.get(s.cwd) ?? 0) + 1);
  return [...seen.entries()].slice(0, limit).map(([dir, count]) => ({ dir, count }));
}

/** Las conversaciones del proyecto (también de sus subcarpetas), la más reciente primero. */
export function chatsIn(sessions: Session[], project: string): Session[] {
  return project ? sessions.filter((s) => inside(project, s.cwd)).sort(byNewest) : [];
}

/** La conversación elegida o, si no vale (abierta o de otro proyecto), la más reciente que se pueda pasar. */
export function pickChat(chats: Session[], id: string): Session | undefined {
  const free = chats.filter((s) => !s.running);
  return free.find((s) => s.id === id) ?? free[0];
}

/** La petición; la historia solo viaja con la foto git (git: lo elegido o, sin elegir, lo que diga el plan o el proyecto). */
export function requestOf(f: HandoffForm, tool: string, account: string, server: string, chat: string, remoteAccount: string, git = true): HandoffReq {
  return { server, tool, account, project: f.project, chat, remoteAccount: remoteAccount.trim(), auth: f.auth, snapshot: f.snapshot,
    history: f.history && git, files: f.files, replace: f.replace };
}

/** Qué falta o qué va a pasar, en la barra de acciones. */
export function hintOf(project: string, chat: Session | undefined, server: string, plan: HandoffPlan | undefined, planError: string | undefined): string {
  if (!project) return "Elige el proyecto.";
  if (!chat) return "Elige una conversación que no esté abierta.";
  if (!server) return "Prepara antes tu servidor.";
  if (planError) return "No se pudo revisar el servidor.";
  if (!plan) return "Revisando el servidor…";
  if (plan.busy && !plan.ready) return "Ya hay un trabajo de este proyecto allí: tráelo de vuelta o reemplázalo.";
  if (!plan.ready) return "Al servidor le falta algo: mira «Comprobación».";
  return "Antes verás lo que se lleva y lo confirmarás.";
}

/** Lo que viajará como cuenta, en palabras del usuario. */
export function authText(plan: HandoffPlan | undefined): string | null {
  if (!plan?.ready) return null;
  return plan.auth === "token" ? "Va tu llave de acceso" : "No va ninguna cuenta";
}

/** Qué foto del código va, en pocas palabras (el panel lateral). */
export function snapshotText(snapshot: string, changes: number | undefined, history = false): string {
  if (snapshot === "rsync") return "El árbol entero";
  const base = changes === undefined ? "Tu código, con git" : `Tu código, con ${changes === 1 ? "1 cambio" : `${changes} cambios`} sin guardar en git`;
  return history ? `${base} y la historia de la rama` : base;
}

/** Cuántos archivos no viajan (HandoffPlan.ignored: ignorados o con secretos), en pocas palabras; null sin plan. */
export function ignoredText(n: number | undefined): string | null {
  if (n === undefined) return null;
  if (n === 0) return "Ninguno con secretos";
  return `${n} ${n === 1 ? "archivo no se lleva" : "archivos no se llevan"} (ignorados o con secretos)`;
}
