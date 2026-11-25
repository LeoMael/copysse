// Lecturas del servidor propio. Las claves empiezan por su grupo de MUTABLE_QUERIES: cualquier operación
// (subir, traer, preparar, quitar…) las invalida.
import { useBridge } from "../bridge/context";
import type { Delivery, HubList, Server } from "../bridge/serverTypes";
import type { Check } from "../bridge/types";
import { useQuery, type Query } from "./useQuery";

const MINUTE = 60_000;

/** Los servidores registrados aquí (no se conecta: es instantáneo). */
export function useServers(): Query<Server[]> {
  const bridge = useBridge();
  return useQuery("servers", () => bridge.Servers(), 5 * MINUTE);
}

/** El servidor de por defecto (o el único); undefined si no hay ninguno o aún no se sabe. */
export function defaultServer(list: Server[] | undefined): Server | undefined {
  return list?.find((s) => s.default) ?? list?.[0];
}

/** La revisión del servidor (una conexión ssh): se guarda unos minutos. */
export function useServerChecks(name: string | undefined): Query<Check[]> {
  const bridge = useBridge();
  return useQuery(name ? `serverChecks:${name}` : null, () => bridge.ServerChecks(name!), 5 * MINUTE);
}

/** Lo que hay en el espacio personal frente a esta cuenta (pull --list), de todos los proyectos. */
export function useHubList(server: string | undefined, tool: string, account: string): Query<HubList> {
  const bridge = useBridge();
  const key = server && tool ? `hubList:${server}:${tool}:${account}` : null;
  return useQuery(key, () => bridge.HubList({ server: server!, tool, account, ids: [], cwd: "" }), MINUTE);
}

/** Las entregas de cuenta del espacio personal. */
export function useDeliveries(server: string | undefined): Query<Delivery[]> {
  const bridge = useBridge();
  return useQuery(server ? `deliveries:${server}` : null, () => bridge.Deliveries(server!), MINUTE);
}
