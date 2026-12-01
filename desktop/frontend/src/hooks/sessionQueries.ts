// Lecturas de Servidor → Sesiones, Estado y ver un chat guardado, y el nombre de este equipo. Las claves empiezan por su grupo
// de MUTABLE_QUERIES: cualquier operación las invalida.
import { useBridge } from "../bridge/context";
import type { AttachCommand, DeviceInfo, ServerChatReq, ServerChatTranscript, ServerSessions, ServerStatus } from "../bridge/sessionTypes";
import { useQuery, type Query } from "./useQuery";

const MINUTE = 60_000;

/** Lo que hay abierto en el servidor (con all, también las conversaciones cerradas). undefined o null = no se pide. */
export function useServerSessions(server: string | null | undefined, all = false): Query<ServerSessions> {
  const bridge = useBridge();
  return useQuery(server == null ? null : `serverSessions:${server}:${all}`, () => bridge.ServerSessions(server!, all), MINUTE);
}

/** La orden para entrar en un traspaso (RemoteHandoff.attach ya la trae: esto la vuelve a mirar). null = no se pide. */
export function useSessionAttach(server: string, id: string | null): Query<AttachCommand> {
  const bridge = useBridge();
  return useQuery(id ? `serverSessions:attach:${server}:${id}` : null, () => bridge.ServerSessionAttach(server, id!), MINUTE);
}

/** El estado del servidor: usuario, copysse, agentes, tmux, git y espacio (una conexión). undefined o null = no se pide. */
export function useServerStatus(server: string | null | undefined): Query<ServerStatus> {
  const bridge = useBridge();
  return useQuery(server == null ? null : `serverStatus:${server}`, () => bridge.ServerStatus(server!), 5 * MINUTE);
}

/** Una página de una conversación guardada en el servidor. Cada página la baja entera: pide páginas grandes. null = no se pide. */
export function useServerChat(req: ServerChatReq | null): Query<ServerChatTranscript> {
  const bridge = useBridge();
  return useQuery(req ? `serverChat:${JSON.stringify(req)}` : null, () => bridge.ServerChatShow(req!), 5 * MINUTE);
}

/** El nombre fijo de este equipo. */
export function useDevice(): Query<DeviceInfo> {
  const bridge = useBridge();
  return useQuery("device", () => bridge.DeviceShow(), 5 * MINUTE);
}
