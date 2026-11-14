// Estado de una operación larga, derivado solo de los eventos del puente.
import type { ChoiceOption, Line, OpEvent } from "../bridge/types";

export type OpPhase = "idle" | "starting" | "running" | "done" | "error";

export interface OpQuestion {
  confirmId: string;
  question: Line;
  danger: boolean;
}

export interface OpChoice {
  chooseId: string;
  question: Line;
  options: ChoiceOption[];
}

export interface OpState {
  phase: OpPhase;
  opId: string | null;
  review: Line[];
  question: OpQuestion | null;
  /** Elección pendiente (op:choose). */
  choice: OpChoice | null;
  result: Line[];
  resume: string[];
  cancelling: boolean;
  /** op:error con canceled: el usuario paró la operación (no es un fallo). */
  canceled: boolean;
}

export type OpAction =
  | { type: "start" }
  | { type: "started"; opId: string }
  | { type: "event"; ev: OpEvent }
  | { type: "answered" }
  | { type: "chosen" }
  | { type: "cancelling" }
  | { type: "failed"; message: string }
  | { type: "reset" };

export const initialOp: OpState = {
  phase: "idle", opId: null, review: [], question: null, choice: null, result: [], resume: [], cancelling: false, canceled: false,
};

function onEvent(s: OpState, ev: OpEvent): OpState {
  switch (ev.type) {
    case "op:review":
      return { ...s, review: ev.payload.lines };
    case "op:confirm": {
      const { confirmId, question, danger } = ev.payload;
      return { ...s, question: { confirmId, question, danger } };
    }
    case "op:choose": {
      const { chooseId, question, options } = ev.payload;
      return { ...s, choice: { chooseId, question, options: options ?? [] } };
    }
    case "op:done":
      return { ...s, phase: "done", question: null, choice: null, result: ev.payload.lines, resume: ev.payload.resume ?? [] };
    case "op:error":
      return { ...s, phase: "error", question: null, choice: null, result: ev.payload.lines, resume: [], canceled: ev.payload.canceled === true };
  }
}

export function opReducer(s: OpState, a: OpAction): OpState {
  switch (a.type) {
    case "start":
      return { ...initialOp, phase: "starting" };
    case "started":
      return { ...s, phase: "running", opId: a.opId };
    case "event":
      return s.phase === "done" || s.phase === "error" ? s : onEvent(s, a.ev);
    case "answered":
      return { ...s, question: null };
    case "chosen":
      return { ...s, choice: null };
    case "cancelling":
      return { ...s, cancelling: true, choice: null };
    case "failed":
      return { ...s, phase: "error", question: null, choice: null, result: [{ kind: "error", text: a.message }] };
    case "reset":
      return initialOp;
  }
}

export function isOpen(s: OpState): boolean {
  return s.phase !== "idle";
}
