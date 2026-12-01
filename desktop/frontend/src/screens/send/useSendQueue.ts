import { useEffect, useEffectEvent, useState } from "react";
import type { Line } from "../../bridge/types";
import { useOperation, type Operation } from "../../hooks/useOperation";
import type { What } from "../types";
import type { StartOp } from "./sendPart";

/** skipped: no se llegó a empezar porque se canceló otra antes. */
export type Outcome = "done" | "error" | "canceled" | "skipped";

export interface PartResult {
  what: What;
  outcome: Outcome;
  lines: Line[];
  /** El archivo creado ("" si no hay). */
  out: string;
}

interface Run {
  /** La primera es la que está en marcha. */
  queue: What[];
  results: PartResult[];
}

export interface SendQueue {
  op: Operation;
  /** La que está en marcha, cuál es y de cuántas. */
  current: { what: What; n: number; total: number } | null;
  /** El resultado de cada una cuando ya no queda ninguna; null mientras. */
  results: PartResult[] | null;
  start: (whats: What[]) => void;
  /** Cerrado el diálogo de una que no salió. */
  closed: () => void;
  clear: () => void;
}

const NOT_STARTED: Line = { kind: "error", text: "No se pudo empezar: revisa sus datos." };
const CANCELED: Line = { kind: "info", text: "No se empezó: cancelaste la anterior." };

/**
 * Una operación tras otra. Si una falla, se sigue con las demás (son independientes) y se dice; si se cancela, las que
 * quedan no se empiezan. `startOf` se lee en el turno de cada una.
 */
export function useSendQueue(startOf: (what: What) => StartOp | null, outOf: (what: What) => string): SendQueue {
  const op = useOperation();
  const [run, setRun] = useState<Run | null>(null);

  const advance = ({ queue, results }: Run) => {
    const [what, ...rest] = queue;
    const start = what && startOf(what);
    if (what && !start) return advance({ queue: rest, results: [...results, { what, outcome: "error", lines: [NOT_STARTED], out: "" }] });
    setRun({ queue, results });
    if (start) void op.run(start);
    else op.reset();
  };
  const settle = (outcome: Outcome, lines: Line[]) => {
    const [what, ...rest] = run?.queue ?? [];
    if (!run || !what) return;
    const results = [...run.results, { what, outcome, lines, out: outcome === "done" ? outOf(what) : "" }];
    if (outcome !== "canceled") return advance({ queue: rest, results });
    advance({ queue: [], results: [...results, ...rest.map((w) => ({ what: w, outcome: "skipped" as const, lines: [CANCELED], out: "" }))] });
  };
  const { phase, result, canceled } = op.state;
  const onDone = useEffectEvent(() => settle("done", result));
  useEffect(() => { if (phase === "done") onDone(); }, [phase]);

  const what = run?.queue[0];
  return {
    op,
    current: run && what ? { what, n: run.results.length + 1, total: run.results.length + run.queue.length } : null,
    results: run && !what ? run.results : null,
    start: (whats) => advance({ queue: whats, results: [] }),
    closed: () => settle(canceled ? "canceled" : "error", result),
    clear: () => setRun(null),
  };
}
