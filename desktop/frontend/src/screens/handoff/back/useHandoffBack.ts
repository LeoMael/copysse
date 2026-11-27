import { useState } from "react";
import type { HandoffBackReq, HandoffEntry } from "../../../bridge/handoffTypes";
import { useHandoffs } from "../../../hooks/handoffQueries";
import { useOperation, type Operation } from "../../../hooks/useOperation";
import type { Query } from "../../../hooks/useQuery";

/** Las opciones de traer de vuelta (en la CLI, --stop, --keep-remote y --keep-auth). */
export type BackOptions = Pick<HandoffBackReq, "stop" | "keepRemote" | "keepAuth">;

export interface HandoffBackState {
  list: Query<HandoffEntry[]>;
  /** El traspaso elegido (undefined mientras se carga o si ya no está). */
  entry: HandoffEntry | undefined;
  options: BackOptions;
  patch: (p: Partial<BackOptions>) => void;
  /** El agente sigue en marcha: hay que marcar «Cerrar el agente» (o esperar). */
  mustStop: boolean;
  op: Operation;
  submit: () => void;
}

/** Estado de «Traer de vuelta el trabajo» del traspaso `id`. */
export function useHandoffBack(id: string): HandoffBackState {
  const list = useHandoffs();
  const entry = list.data?.find((h) => h.id === id);
  const [options, setOptions] = useState<BackOptions>({ stop: false, keepRemote: false, keepAuth: false });
  const patch = (p: Partial<BackOptions>) => setOptions((o) => ({ ...o, ...p }));
  const op = useOperation();
  const mustStop = entry?.state === "running" && !entry.returned && !options.stop;
  const submit = () => {
    if (!entry || mustStop) return;
    void op.run((b) => b.StartHandoffBack({ id: entry.id, server: entry.server, ...options,
      keepAuth: options.keepAuth && !options.keepRemote && entry.auth === "token" }));
  };
  return { list, entry, options, patch, mustStop, op, submit };
}
