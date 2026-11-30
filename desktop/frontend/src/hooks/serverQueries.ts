// Lecturas del servidor propio. Las claves empiezan por su grupo de MUTABLE_QUERIES: cualquier operación
// (subir, traer, preparar, quitar…) las invalida.
import { useBridge } from "../bridge/context";
import type { ChatVersions, ServerContent, StoredChatRef } from "../bridge/contentTypes";
import type { Delivery, HubList, PushReq, Server } from "../bridge/serverTypes";
import type { PushPreview, SSHKeyInfo, TeamEntry } from "../bridge/teamTypes";
import type { Check } from "../bridge/types";
import { useQuery, type Query } from "./useQuery";

const MINUTE = 60_000;

/** Los servidores registrados aquí (no se conecta: es instantáneo). */
export function useServers(): Query<Server[]> {
  const bridge = useBridge();
  return useQuery("servers", () => bridge.Servers(), 5 * MINUTE);
}

/** Tus servidores personales: los de un grupo (copysse-<grupo>) van en la pantalla Grupo. */
export function personalServers(list: Server[] | undefined): Server[] | undefined {
  return list?.filter((s) => !s.team);
}

/** El servidor personal de por defecto (o el único); undefined si no hay ninguno o aún no se sabe. */
export function defaultServer(list: Server[] | undefined): Server | undefined {
  const own = personalServers(list);
  return own?.find((s) => s.default) ?? own?.[0];
}

/** La revisión del servidor (una conexión ssh): se guarda unos minutos. */
export function useServerChecks(name: string | undefined): Query<Check[]> {
  const bridge = useBridge();
  return useQuery(name ? `serverChecks:${name}` : null, () => bridge.ServerChecks(name!), 5 * MINUTE);
}

/** Lo que hay en el espacio (el personal, o el del grupo `team`) frente a esta cuenta (pull --list), de todos los proyectos. */
export function useHubList(server: string | undefined, team: string, tool: string, account: string): Query<HubList> {
  const bridge = useBridge();
  const key = server && tool ? `hubList:${server}:${team}:${tool}:${account}` : null;
  return useQuery(key, () => bridge.HubList({ server: server!, tool, account, ids: [], cwd: "", team }), MINUTE);
}

/** Los grupos de este equipo, con su consentimiento (una conexión por grupo). */
export function useTeams(): Query<TeamEntry[]> {
  const bridge = useBridge();
  return useQuery("teams", () => bridge.TeamList(), 5 * MINUTE);
}

/** Lo que subiría `req` (push --dry-run): en un grupo, con los posibles secretos. null = no se pide. */
export function usePushPreview(req: PushReq | null): Query<PushPreview> {
  const bridge = useBridge();
  const key = req ? `pushPreview:${JSON.stringify(req)}` : null;
  return useQuery(key, () => bridge.HubPushPreview(req!), MINUTE);
}

/** Las entregas de cuenta del espacio personal. */
export function useDeliveries(server: string | undefined): Query<Delivery[]> {
  const bridge = useBridge();
  return useQuery(server ? `deliveries:${server}` : null, () => bridge.Deliveries(server!), MINUTE);
}

/** Tu llave pública ssh (no se conecta). Con `enabled` false no se pide: solo cuando se quiere ver. */
export function useSSHKey(enabled: boolean): Query<SSHKeyInfo> {
  const bridge = useBridge();
  return useQuery(enabled ? "sshKey" : null, () => bridge.SSHKey(), 5 * MINUTE);
}

/** Lo que hay en el servidor `name` y en los grupos (server show: una conexión por espacio). null = no se pide. */
export function useServerContent(name: string | null): Query<ServerContent> {
  const bridge = useBridge();
  return useQuery(name === null ? null : `serverContent:${name}`, () => bridge.ServerShow(name!), MINUTE);
}

/** Las versiones guardadas de una conversación. */
export function useChatVersions(ref: StoredChatRef): Query<ChatVersions> {
  const bridge = useBridge();
  return useQuery(`chatVersions:${ref.server}:${ref.team}:${ref.tool}:${ref.id}`, () => bridge.ServerChatVersions(ref), MINUTE);
}
