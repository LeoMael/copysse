// Lo que hay abierto en el servidor además de los traspasos (puente simulado): una conversación de Claude abierta sin copysse, otra
// cerrada y un codex suelto.
import type { RemoteChat, RemoteProc } from "../sessionTypes";

const MIN = 60_000;

export function remoteProc(tool: string, pid: number, cwd: string, minutes: number, now = Date.now()): RemoteProc {
  const started = new Date(now - minutes * MIN);
  return { tool, pid, cwd, started: started.toISOString(), ref: `${tool}:${pid}@${Math.floor(started.getTime() / 1000)}` };
}

function chat(id: string, title: string, project: string, extra: Partial<RemoteChat>): RemoteChat {
  return { tool: "claude", account: "default", id, title, project, cwd: `/home/copysse/${project}`, lastUsed: new Date(Date.now() - 30 * MIN).toISOString(),
    created: new Date(Date.now() - 600 * MIN).toISOString(), size: 310_000, messages: 42, state: "idle", open: null, handoff: "", ref: `claude:${extra.account ?? "default"}:${id}`, ...extra };
}

export function initialRemoteChats(): RemoteChat[] {
  return [
    chat("6a7b8c9d-0000-4000-8000-00000000bb01", "Copias de seguridad de la base", "ops", { state: "open", open: remoteProc("claude", 2_113, "/home/copysse/ops", 95) }),
    chat("6a7b8c9d-0000-4000-8000-00000000bb02", "Actualizar nginx", "ops", { lastUsed: "2026-11-20T09:00:00Z" }),
  ];
}

export const initialRemoteProcs = (): RemoteProc[] => [remoteProc("codex", 3_377, "/home/copysse/scripts", 12)];
