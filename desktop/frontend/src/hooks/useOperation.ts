import { useCallback, useEffect, useReducer, useState } from "react";
import type { Bridge } from "../bridge/api";
import { useBridge, useQueryCache } from "../bridge/context";
import { MUTABLE_QUERIES } from "../lib/queryCache";
import { errorMessage } from "../bridge/errors";
import { initialOp, opReducer, type OpState } from "./opState";
import { OpSubscription } from "./opSubscription";

export interface Operation {
  state: OpState;
  /** Arranca la operación. `start` llama a un Start* del puente; no se guarda en ningún sitio. */
  run: (start: (bridge: Bridge) => Promise<string>) => Promise<void>;
  answer: (yes: boolean) => void;
  /** Responde a la elección pendiente (op:choose). Para no elegir nada, `cancel`. */
  choose: (optionId: string) => void;
  /** Responde al dato pendiente (op:input). El valor no se guarda: quien llama ya vació su campo. */
  input: (value: string) => void;
  cancel: () => void;
  reset: () => void;
}

export function useOperation(): Operation {
  const bridge = useBridge();
  const [state, dispatch] = useReducer(opReducer, initialOp);
  // op:open_url no abre nada: la herramienta (claude setup-token) ya abre el navegador y abrirlo también
  // aquí daría dos pestañas. La URL queda en el estado para el botón "Abrir enlace".
  // Al terminar (bien o mal) se invalidan las lecturas que una operación puede cambiar: las vistas se
  // actualizan solas sin vaciarse (stale-while-revalidate).
  const cache = useQueryCache();
  const [sub] = useState(() => new OpSubscription(bridge, (ev) => {
    dispatch({ type: "event", ev });
    if (ev.type === "op:done" || ev.type === "op:error") cache.invalidate(MUTABLE_QUERIES);
  }));
  useEffect(() => () => sub.stop(), [sub]);

  const run = useCallback(async (start: (b: Bridge) => Promise<string>) => {
    dispatch({ type: "start" });
    sub.listen();
    try {
      const opId = await start(bridge);
      dispatch({ type: "started", opId });
      sub.bind(opId);
    } catch (e) {
      sub.stop();
      dispatch({ type: "failed", message: errorMessage(e) });
    }
  }, [bridge, sub]);

  const { opId, question, choice, input: pending } = state;
  const answer = useCallback((yes: boolean) => {
    if (!opId || !question) return;
    dispatch({ type: "answered" });
    bridge.Answer(opId, question.confirmId, yes).catch((e: unknown) => dispatch({ type: "failed", message: errorMessage(e) }));
  }, [bridge, opId, question]);

  const choose = useCallback((optionId: string) => {
    if (!opId || !choice) return;
    dispatch({ type: "chosen" });
    bridge.Choose(opId, choice.chooseId, optionId).catch((e: unknown) => dispatch({ type: "failed", message: errorMessage(e) }));
  }, [bridge, opId, choice]);

  const input = useCallback((value: string) => {
    if (!opId || !pending) return;
    dispatch({ type: "inputSent" });
    bridge.Input(opId, pending.inputId, value).catch((e: unknown) => dispatch({ type: "failed", message: errorMessage(e) }));
  }, [bridge, opId, pending]);

  const cancel = useCallback(() => {
    if (!opId) return;
    dispatch({ type: "cancelling" });
    bridge.Cancel(opId).catch((e: unknown) => dispatch({ type: "failed", message: errorMessage(e) }));
  }, [bridge, opId]);

  const reset = useCallback(() => {
    sub.stop();
    dispatch({ type: "reset" });
  }, [sub]);

  return { state, run, answer, choose, input, cancel, reset };
}
