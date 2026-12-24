// Lecturas de conectar un servidor, sus workspaces, lo suelto y el resumen. Las claves empiezan por su grupo de MUTABLE_QUERIES:
// cualquier operación las invalida.
import { useCallback } from "react";
import { useBridge, useQueryCache } from "../bridge/context";
import type { LocalKey, SSHHost } from "../bridge/connectTypes";
import type { LooseItem, ServerSummary, WorkspaceList } from "../bridge/workspaceTypes";
import { useQuery, type Query } from "./useQuery";

const MINUTE = 60_000;

/** Los workspaces del servidor (una conexión); con items, también cuánto hay dentro. undefined o null = no se pide. */
export function useWorkspaces(server: string | null | undefined, items = false): Query<WorkspaceList> {
  const bridge = useBridge();
  return useQuery(server ? `workspaces:${server}:${items}` : null, () => bridge.Workspaces(server!, items), MINUTE);
}

/** El servidor de un vistazo (una conexión). undefined o null = no se pide. */
export function useServerSummary(server: string | null | undefined): Query<ServerSummary> {
  const bridge = useBridge();
  return useQuery(server ? `serverSummary:${server}` : null, () => bridge.ServerSummary(server!), MINUTE);
}

/** Lo que hay suelto en el servidor (una conexión). undefined o null = no se pide. */
export function useLooseList(server: string | null | undefined): Query<LooseItem[]> {
  const bridge = useBridge();
  return useQuery(server ? `looseList:${server}` : null, () => bridge.LooseList(server!), MINUTE);
}

/** Las llaves privadas de ~/.ssh (no se conecta). */
export function useLocalKeys(enabled = true): Query<LocalKey[]> {
  const bridge = useBridge();
  return useQuery(enabled ? "localKeys" : null, () => bridge.LocalSSHKeys(), MINUTE);
}

/** Los alias de ~/.ssh/config (no se conecta). */
export function useSSHHosts(): Query<SSHHost[]> {
  const bridge = useBridge();
  return useQuery("sshHosts", () => bridge.SSHHosts(), MINUTE);
}

/** Elegir y desconectar un servidor: la lista se actualiza sola. Si falla, rechaza con { message }. */
export function useServerSwitch(): { select: (name: string) => Promise<void>; disconnect: (name: string) => Promise<void> } {
  const bridge = useBridge();
  const cache = useQueryCache();
  return {
    select: useCallback(async (name) => { await bridge.SelectServer(name); cache.invalidate(["servers"]); }, [bridge, cache]),
    disconnect: useCallback(async (name) => { await bridge.ServerDisconnect(name); cache.invalidate(["servers", "serverSummary"]); }, [bridge, cache]),
  };
}
