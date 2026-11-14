// Ejecuta un guion de pasos como si fuera una operación larga del backend.
import type { Line } from "../types";
import type { OpEmitter } from "./emitter";

export type Step =
  | { kind: "review"; lines: Line[] }
  | { kind: "confirm"; question: Line; danger: boolean }
  /** Pregunta normal en la que "No" no termina la operación: sigue con los pasos de `then`. */
  | { kind: "ask"; question: Line; then: (yes: boolean) => Step[] }
  /** Desde aquí la cancelación se ignora (fase de instalación). */
  | { kind: "install" }
  | { kind: "effect"; run: () => void }
  | { kind: "done"; lines: Line[]; resume?: string[] }
  | { kind: "error"; lines: Line[] };

interface OpRun {
  cancelled: boolean;
  installing: boolean;
  pending?: { confirmId: string; resolve: (yes: boolean) => void };
}

const CANCELLED: Line[] = [{ kind: "warn", text: "Operación cancelada: no se cambió nada." }];
const DECLINED: Line[] = [{ kind: "warn", text: "Respondiste que no: no se cambió nada." }];

export class OpRunner {
  private runs = new Map<string, OpRun>();
  private seq = 0;

  constructor(
    private emitter: OpEmitter,
    private delayMs: number,
  ) {}

  start(steps: Step[]): string {
    const opId = `op-${++this.seq}`;
    const run: OpRun = { cancelled: false, installing: false };
    this.runs.set(opId, run);
    void this.play(opId, run, steps).finally(() => this.runs.delete(opId));
    return opId;
  }

  answer(opId: string, confirmId: string, yes: boolean): void {
    const p = this.runs.get(opId)?.pending;
    if (!p || p.confirmId !== confirmId) throw { message: "No hay ninguna pregunta pendiente con ese id." };
    p.resolve(yes);
  }

  cancel(opId: string): void {
    const run = this.runs.get(opId);
    if (!run || run.installing) return;
    run.cancelled = true;
    run.pending?.resolve(false);
  }

  private sleep(): Promise<void> {
    return new Promise((r) => setTimeout(r, this.delayMs));
  }

  private async play(opId: string, run: OpRun, steps: Step[]): Promise<void> {
    const queue = [...steps];
    let n = 0;
    for (let step = queue.shift(); step; step = queue.shift()) {
      await this.sleep();
      if (run.cancelled) return this.fail(opId, CANCELLED, true);
      if (step.kind === "ask") {
        const yes = await this.prompt(opId, run, { confirmId: `c${++n}`, question: step.question, danger: false });
        if (run.cancelled) return this.fail(opId, CANCELLED, true);
        queue.unshift(...step.then(yes));
      } else if (!(await this.playStep(opId, run, step, `c${++n}`))) return;
    }
  }

  /** Devuelve false si la operación terminó. */
  private async playStep(opId: string, run: OpRun, step: Exclude<Step, { kind: "ask" }>, confirmId: string): Promise<boolean> {
    switch (step.kind) {
      case "review":
        this.emitter.emit({ type: "op:review", payload: { opId, lines: step.lines } });
        return true;
      case "confirm":
        return this.ask(opId, run, step, confirmId);
      case "install":
        run.installing = true;
        return true;
      case "effect":
        step.run();
        return true;
      case "done":
        this.emitter.emit({ type: "op:done", payload: { opId, lines: step.lines, resume: step.resume ?? [] } });
        return false;
      case "error":
        this.fail(opId, step.lines);
        return false;
    }
  }

  private async prompt(opId: string, run: OpRun, q: { confirmId: string; question: Line; danger: boolean }): Promise<boolean> {
    const yes = await new Promise<boolean>((resolve) => {
      run.pending = { confirmId: q.confirmId, resolve };
      this.emitter.emit({ type: "op:confirm", payload: { opId, ...q } });
    });
    run.pending = undefined;
    return yes;
  }

  private async ask(opId: string, run: OpRun, step: Extract<Step, { kind: "confirm" }>, confirmId: string) {
    const yes = await this.prompt(opId, run, { confirmId, question: step.question, danger: step.danger });
    if (yes && !run.cancelled) return true;
    this.fail(opId, run.cancelled ? CANCELLED : DECLINED, true);
    return false;
  }

  private fail(opId: string, lines: Line[], canceled = false): void {
    this.emitter.emit({ type: "op:error", payload: { opId, lines, canceled } });
  }
}
