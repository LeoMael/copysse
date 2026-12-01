import { useCallback, useEffect, useReducer, useState } from "react";
import type { Bridge } from "../bridge/api";
import { useBridge, useQueryCache } from "../bridge/context";
import { MUTABLE_QUERIES } from "../lib/queryCache";
import { errorMessage } from "../bridge/errors";
import { initialOp, opReducer, type OpAction, type OpState } from "./opState";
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
  const live = useLiveOp(bridge);
  const [sub] = useState(() => new OpSubscription(bridge, (ev) => {
    dispatch({ type: "event", ev });
    if (ev.type === "op:done" || ev.type === "op:error") {
      live.end();
      cache.invalidate(MUTABLE_QUERIES);
    }
  }));
  useEffect(() => () => sub.stop(), [sub]);

  const run = useCallback(async (start: (b: Bridge) => Promise<string>) => {
    const turn = live.begin();
    dispatch({ type: "start" });
    sub.listen();
    try {
      const opId = await start(bridge);
      if (!live.bind(turn, opId)) return; // ya nadie la espera: se canceló
      dispatch({ type: "started", opId });
      sub.bind(opId);
    } catch (e) {
      if (!live.current(turn)) return;
      sub.stop();
      dispatch({ type: "failed", message: errorMessage(e) });
    }
  }, [bridge, sub, live]);

  const { answer, choose, input, cancel } = useReplies(bridge, state, dispatch);
  const reset = useCallback(() => {
    live.drop();
    sub.stop();
    dispatch({ type: "reset" });
  }, [sub, live]);

  return { state, run, answer, choose, input, cancel, reset };
}

/** La operación que espera una pantalla. Si la pantalla se va o empieza otra, se cancela: nadie contestaría sus preguntas. */
class LiveOp {
  private turn = 0;
  private opId: string | null = null;
  private readonly bridge: Bridge;

  constructor(bridge: Bridge) {
    this.bridge = bridge;
  }

  /** Empieza una operación (y cancela la anterior, si seguía). */
  begin(): number {
    this.drop();
    return this.turn;
  }

  current(turn: number): boolean {
    return turn === this.turn;
  }

  /** Ya se sabe su id. false: nadie la espera ya, y se cancela. */
  bind(turn: number, opId: string): boolean {
    if (this.current(turn)) this.opId = opId;
    else this.cancel(opId);
    return this.current(turn);
  }

  end(): void {
    this.opId = null;
  }

  drop(): void {
    this.turn++;
    if (this.opId) this.cancel(this.opId);
    this.opId = null;
  }

  private cancel(opId: string): void {
    this.bridge.Cancel(opId).catch(() => {}); // ya había terminado
  }
}

function useLiveOp(bridge: Bridge): LiveOp {
  const [live] = useState(() => new LiveOp(bridge));
  useEffect(() => () => live.drop(), [live]);
  return live;
}

type Replies = Pick<Operation, "answer" | "choose" | "input" | "cancel">;

/**
 * Las respuestas a lo que pide la operación en curso. Cada una se ignora si no hay nada pendiente; si el
 * puente falla al recibirla, la operación pasa a error.
 */
function useReplies(bridge: Bridge, state: OpState, dispatch: (a: OpAction) => void): Replies {
  const { opId, question, choice, input: pending } = state;
  const send = useCallback((action: OpAction, call: () => Promise<unknown>) => {
    dispatch(action);
    call().catch((e: unknown) => dispatch({ type: "failed", message: errorMessage(e) }));
  }, [dispatch]);
  return {
    answer: useCallback((yes: boolean) => {
      if (opId && question) send({ type: "answered" }, () => bridge.Answer(opId, question.confirmId, yes));
    }, [bridge, send, opId, question]),
    choose: useCallback((optionId: string) => {
      if (opId && choice) send({ type: "chosen" }, () => bridge.Choose(opId, choice.chooseId, optionId));
    }, [bridge, send, opId, choice]),
    input: useCallback((value: string) => {
      if (opId && pending) send({ type: "inputSent" }, () => bridge.Input(opId, pending.inputId, value));
    }, [bridge, send, opId, pending]),
    cancel: useCallback(() => {
      if (opId) send({ type: "cancelling" }, () => bridge.Cancel(opId));
    }, [bridge, send, opId]),
  };
}
