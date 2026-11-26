// Lo que comparten los guiones simulados de subir y bajar conversaciones (espacio personal y grupos).
import type { HubChat, SyncStatus } from "../serverTypes";
import type { Line } from "../types";
import { withStatus } from "./serverData";
import type { MockState } from "./state";
import { ME } from "./teamData";

export const info = (text: string): Line => ({ kind: "info", text });
export const PROJECTS: Record<string, string> = { api: "/home/mael/proyectos/api", web: "/home/mael/proyectos/web" };
export const PUSHABLE: SyncStatus[] = ["local_only", "local_newer", "diverged"];
export const PULLABLE: SyncStatus[] = ["server_only", "server_newer", "diverged"];
export const chatLine = (c: HubChat): Line => info(`  ${c.tool}  «${c.title}»  ${c.statusLabel}`);
export const count = (n: number) => (n === 1 ? "1 conversación" : `${n} conversaciones`);

/** Las conversaciones del espacio (personal o del grupo) elegidas por id o, sin ids, por su estado. */
export function pick(st: MockState, team: string, tool: string, ids: string[], states: SyncStatus[]): HubChat[] {
  return st.chatsOf(team).filter((c) => (!tool || c.tool === tool) && (ids.length ? ids.includes(c.id) : states.includes(c.status)));
}

/** Tras subir o bajar, quedan al día. */
export function settle(st: MockState, team: string, chosen: HubChat[]): void {
  const ids = new Set(chosen.map((c) => c.id));
  st.setChats(team, st.chatsOf(team).map((c) => (ids.has(c.id) ? withStatus({ ...c, by: c.by || ME }, "up_to_date") : c)));
}

export const spaceHead = (name: string, target: string, team: string): Line =>
  info(`Servidor ${name} (${target}), ${team ? `grupo ${team}` : "espacio personal"}`);
