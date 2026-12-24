// Estado de una operación larga, derivado solo de los eventos del puente.
import type { HandoffReturn, HandoffStarted } from "../bridge/handoffTypes";
import type { OpConfirmDetails } from "../bridge/opTypes";
import type { ChoiceOption, Line, OpEvent } from "../bridge/types";
import { confirmDetailsOf } from "../lib/confirmDetails";

export type OpPhase = "idle" | "starting" | "running" | "done" | "error";

/** Con los detalles de su kind (los que enseña ConfirmDetails). */
export interface OpQuestion extends OpConfirmDetails {
  confirmId: string;
  /** Qué se pregunta (el id del motor; "" si no llegó). */
  kind: string;
  question: Line;
  danger: boolean;
}

export interface OpChoice {
  chooseId: string;
  question: Line;
  options: ChoiceOption[];
}

/** Dato pedido por la herramienta (op:input). El valor nunca entra en el estado. */
export interface OpInput {
  inputId: string;
  prompt: Line;
  secret: boolean;
}

export interface OpState {
  phase: OpPhase;
  opId: string | null;
  review: Line[];
  question: OpQuestion | null;
  /** Elección pendiente (op:choose). */
  choice: OpChoice | null;
  /** Dato pendiente (op:input). */
  input: OpInput | null;
  /** Última URL que pidió abrir la operación (op:open_url). No se abre sola: solo con el botón "Abrir enlace". */
  openUrl: string | null;
  result: Line[];
  resume: string[];
  /** En paralelo a resume: de quién es la conversación si continuarla crea una rama tuya ("" si es tuya). */
  resumeFork: string[];
  /** StartTeamMembers: los nombres de las llaves del grupo. */
  memberKeys: string[];
  /** StartHandoff: el traspaso hecho y cómo ver el agente. */
  handoff: HandoffStarted | null;
  /** StartHandoffBack: lo que volvió, con los conflictos. */
  back: HandoffReturn | null;
  /** StartWorkspacePair: el código para otro equipo, solo mientras se enseña ("" si no hay). */
  secretCode: string;
  cancelling: boolean;
  /** op:error con canceled: el usuario paró la operación (no es un fallo). */
  canceled: boolean;
  /** op:error con fallback: conviene pasar al método manual. */
  fallback: boolean;
}

export type OpAction =
  | { type: "start" }
  | { type: "started"; opId: string }
  | { type: "event"; ev: OpEvent }
  | { type: "answered" }
  | { type: "chosen" }
  | { type: "inputSent" }
  | { type: "cancelling" }
  | { type: "failed"; message: string }
  | { type: "reset" };

export const initialOp: OpState = {
  phase: "idle", opId: null, review: [], question: null, choice: null, input: null, openUrl: null,
  result: [], resume: [], resumeFork: [], memberKeys: [], handoff: null, back: null, secretCode: "", cancelling: false, canceled: false, fallback: false,
};

const ENDED = { question: null, choice: null, input: null } as const;

function onEvent(s: OpState, ev: OpEvent): OpState {
  switch (ev.type) {
    case "op:review":
      return { ...s, review: ev.payload.lines };
    case "op:confirm": {
      const { confirmId, kind, question, danger } = ev.payload;
      return { ...s, question: { confirmId, kind: kind ?? "", question, danger, ...confirmDetailsOf(ev.payload) } };
    }
    case "op:choose": {
      const { chooseId, question, options } = ev.payload;
      return { ...s, choice: { chooseId, question, options: options ?? [] } };
    }
    case "op:open_url":
      return { ...s, openUrl: ev.payload.url };
    case "op:input": {
      const { inputId, prompt, secret } = ev.payload;
      return { ...s, input: { inputId, prompt, secret: secret === true } };
    }
    case "op:done":
      return { ...s, ...ENDED, phase: "done", result: ev.payload.lines, resume: ev.payload.resume ?? [], resumeFork: ev.payload.resumeFork ?? [],
        memberKeys: ev.payload.memberKeys ?? [], handoff: ev.payload.handoff ?? null, back: ev.payload.back ?? null, secretCode: ev.payload.secretCode ?? "" };
    case "op:error": {
      const { lines, canceled, fallback } = ev.payload;
      return { ...s, ...ENDED, phase: "error", result: lines, resume: [], resumeFork: [], memberKeys: [], canceled: canceled === true,
        fallback: fallback === true };
    }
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
    case "inputSent":
      return { ...s, input: null };
    case "cancelling":
      return { ...s, cancelling: true, choice: null, input: null };
    case "failed":
      return { ...s, ...ENDED, phase: "error", result: [{ kind: "error", text: a.message }] };
    case "reset":
      return initialOp;
  }
}
