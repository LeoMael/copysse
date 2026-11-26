// Lecturas de «Pasar el trabajo al servidor». Las claves empiezan por su grupo de MUTABLE_QUERIES: cualquier operación
// (pasar, traer de vuelta, subir copysse…) las invalida.
import { useBridge } from "../bridge/context";
import type { HandoffEntry, HandoffPlan, HandoffReq } from "../bridge/handoffTypes";
import { useQuery, type Query } from "./useQuery";

const MINUTE = 60_000;

/** Los traspasos de este equipo con lo que dice cada servidor (una conexión por servidor; sin traspasos, ninguna). */
export function useHandoffs(): Query<HandoffEntry[]> {
  const bridge = useBridge();
  return useQuery("handoffs", () => bridge.HandoffStatus(), MINUTE);
}

/** Lo que haría pasar el trabajo con `req` (handoff --dry-run: dos conexiones). null = aún no se puede pedir. */
export function useHandoffPlan(req: HandoffReq | null): Query<HandoffPlan> {
  const bridge = useBridge();
  const key = req ? `handoffPlan:${JSON.stringify(req)}` : null;
  return useQuery(key, () => bridge.HandoffPreview(req!), MINUTE);
}
