// Ejecuta un guion de pasos como si fuera una operación larga del backend.
import type { HandoffReturn, HandoffStarted } from "../handoffTypes";
import type { OpConfirmDetails } from "../opTypes";
import type { ChoiceOption, Line } from "../types";
import { confirmDetailsOf } from "../../lib/confirmDetails";
import type { OpEmitter } from "./emitter";

/** Lo que acompaña a una pregunta: el id del motor (op:confirm.kind) y sus detalles (la memoria que vuelve, lo que se borra…). */
interface QuestionInfo extends OpConfirmDetails { id?: string }

export type Step =
  | { kind: "review"; lines: Line[] }
  | ({ kind: "confirm"; question: Line; danger: boolean } & QuestionInfo)
  /** Pregunta en la que "No" no termina la operación: sigue con los pasos de `then` (normal salvo con danger). */
  | ({ kind: "ask"; question: Line; danger?: boolean; then: (yes: boolean) => Step[] } & QuestionInfo)
  /** Elección entre varias opciones (op:choose); sigue con los pasos de `then`. Cancelar la termina. */
  | { kind: "choose"; question: Line; options: ChoiceOption[]; then: (optionId: string) => Step[] }
  /** La herramienta pide abrir una página (op:open_url). */
  | { kind: "openUrl"; url: string }
  /** La herramienta pide un dato (op:input); `then` lo comprueba y lo descarta: nunca se guarda. */
  | { kind: "input"; prompt: Line; secret: boolean; then: (value: string) => Step[] }
  /** Desde aquí la cancelación se ignora (fase de instalación). */
  | { kind: "install" }
  | { kind: "effect"; run: () => void }
  | { kind: "done"; lines: Line[]; resume?: string[]; resumeFork?: string[]; memberKeys?: string[]; handoff?: HandoffStarted; back?: HandoffReturn; secretCode?: string }
  | { kind: "error"; lines: Line[]; canceled?: boolean; fallback?: boolean; needsPassword?: boolean };

interface OpRun {
  cancelled: boolean;
  installing: boolean;
  pending?: { confirmId: string; resolve: (yes: boolean) => void };
  choosing?: { chooseId: string; options: string[]; resolve: (optionId: string | null) => void };
  inputting?: { inputId: string; resolve: (value: string | null) => void };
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

  choose(opId: string, chooseId: string, optionId: string): void {
    const c = this.runs.get(opId)?.choosing;
    if (!c || c.chooseId !== chooseId) throw { message: "No hay ninguna elección pendiente con ese id." };
    if (!c.options.includes(optionId)) throw { message: "Esa opción no está entre las ofrecidas." };
    c.resolve(optionId);
  }

  input(opId: string, inputId: string, value: string): void {
    const i = this.runs.get(opId)?.inputting;
    if (!i || i.inputId !== inputId) throw { message: "No hay ningún dato pendiente con ese id." };
    i.resolve(value);
  }

  cancel(opId: string): void {
    const run = this.runs.get(opId);
    if (!run || run.installing) return;
    run.cancelled = true;
    run.pending?.resolve(false);
    run.choosing?.resolve(null);
    run.inputting?.resolve(null);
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
        const yes = await this.prompt(opId, run, { confirmId: `c${++n}`, question: step.question, danger: step.danger === true, info: step });
        if (run.cancelled) return this.fail(opId, CANCELLED, true);
        queue.unshift(...step.then(yes));
      } else if (step.kind === "choose") {
        const optionId = await this.pick(opId, run, step, `ch${++n}`);
        if (run.cancelled || optionId === null) return this.fail(opId, CANCELLED, true);
        queue.unshift(...step.then(optionId));
      } else if (step.kind === "input") {
        const value = await this.request(opId, run, step, `in${++n}`);
        if (run.cancelled || value === null) return this.fail(opId, CANCELLED, true);
        queue.unshift(...step.then(value));
      } else if (!(await this.playStep(opId, run, step, `c${++n}`))) return;
    }
  }

  /** Devuelve false si la operación terminó. */
  private async playStep(opId: string, run: OpRun, step: Exclude<Step, { kind: "ask" | "choose" | "input" }>, confirmId: string): Promise<boolean> {
    switch (step.kind) {
      case "review":
        this.emitter.emit({ type: "op:review", payload: { opId, lines: step.lines } });
        return true;
      case "confirm":
        return this.ask(opId, run, step, confirmId);
      case "openUrl":
        this.emitter.emit({ type: "op:open_url", payload: { opId, url: step.url } });
        return true;
      case "install":
        run.installing = true;
        return true;
      case "effect":
        step.run();
        return true;
      case "done":
        this.emitter.emit({ type: "op:done", payload: { opId, lines: step.lines, resume: step.resume ?? [], resumeFork: step.resumeFork ?? [],
          memberKeys: step.memberKeys ?? [], ...(step.handoff ? { handoff: step.handoff } : {}), ...(step.secretCode ? { secretCode: step.secretCode } : {}), ...(step.back ? { back: step.back } : {}) } });
        return false;
      case "error":
        this.fail(opId, step.lines, step.canceled, step.fallback, step.needsPassword);
        return false;
    }
  }

  private async prompt(opId: string, run: OpRun, q: { confirmId: string; question: Line; danger: boolean; info: QuestionInfo }): Promise<boolean> {
    const { confirmId, question, danger, info } = q;
    const yes = await new Promise<boolean>((resolve) => {
      run.pending = { confirmId, resolve };
      this.emitter.emit({ type: "op:confirm", payload: { opId, confirmId, kind: info.id ?? "", question, danger, ...confirmDetailsOf(info) } });
    });
    run.pending = undefined;
    return yes;
  }

  private async pick(opId: string, run: OpRun, step: Extract<Step, { kind: "choose" }>, chooseId: string): Promise<string | null> {
    const optionId = await new Promise<string | null>((resolve) => {
      run.choosing = { chooseId, options: step.options.map((o) => o.id), resolve };
      this.emitter.emit({ type: "op:choose", payload: { opId, chooseId, question: step.question, options: step.options } });
    });
    run.choosing = undefined;
    return optionId;
  }

  private async request(opId: string, run: OpRun, step: Extract<Step, { kind: "input" }>, inputId: string): Promise<string | null> {
    const value = await new Promise<string | null>((resolve) => {
      run.inputting = { inputId, resolve };
      this.emitter.emit({ type: "op:input", payload: { opId, inputId, prompt: step.prompt, secret: step.secret } });
    });
    run.inputting = undefined;
    return value;
  }

  private async ask(opId: string, run: OpRun, step: Extract<Step, { kind: "confirm" }>, confirmId: string) {
    const yes = await this.prompt(opId, run, { confirmId, question: step.question, danger: step.danger, info: step });
    if (yes && !run.cancelled) return true;
    this.fail(opId, run.cancelled ? CANCELLED : DECLINED, true);
    return false;
  }

  private fail(opId: string, lines: Line[], canceled = false, fallback = false, needsPassword = false): void {
    this.emitter.emit({ type: "op:error", payload: { opId, lines, canceled, ...(fallback ? { fallback } : {}), ...(needsPassword ? { needsPassword } : {}) } });
  }
}
