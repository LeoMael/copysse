// Eventos de las operaciones largas (Start*): lo que emite internal/desktop con op:*.
import type { ChatRemoveInfo } from "./contentTypes";
import type { TrashEmptyInfo } from "./chatTypes";
import type { ExtCode } from "./extTypes";
import type { DeliveryInfo, ServerStopInfo } from "./sessionTypes";
import type { HandoffMemory, HandoffReturn, HandoffStarted } from "./handoffTypes";
import type { ChoiceOption, Line } from "./types";

export interface OpReviewPayload {
  opId: string;
  lines: Line[];
}
/** Lo que acompaña a algunas preguntas, según su kind. */
export interface OpConfirmDetails {
  /** memory: lo que traería. */
  memory?: HandoffMemory;
  /** server_chat_rm y server_ext_rm: lo que se borra del servidor. */
  remove?: ChatRemoveInfo;
  /** trash_empty: lo que se borra para siempre. */
  trash?: TrashEmptyInfo;
  /** runs_code y ext_plugin: qué ejecuta cada una. */
  code?: ExtCode[];
  /** with_secrets: qué secretos viajan (nombres o tipos, nunca valores). */
  secrets?: string[];
  /** server_stop y handoff_stop: lo que se va a parar. */
  stop?: ServerStopInfo;
  /** no_delivery_passphrase, keep_no_passphrase y unverified_delivery: la entrega. */
  delivery?: DeliveryInfo;
}
/** kind: qué se pregunta (el id del motor: handoff_token, keep_auth, memory…). */
export interface OpConfirmPayload extends OpConfirmDetails { opId: string; confirmId: string; kind?: string; question: Line; danger: boolean }
/** Una elección entre varias opciones; se responde con Choose(opId, chooseId, optionId). */
export interface OpChoosePayload {
  opId: string;
  chooseId: string;
  question: Line;
  options: ChoiceOption[];
}
/** La herramienta quiere abrir una página (URL https:// validada por el backend). */
export interface OpOpenUrlPayload { opId: string; url: string }
/**
 * La herramienta pide un dato (p. ej., el código del navegador); se responde con Input(opId, inputId, value).
 * `secret`: campo de contraseña; el valor viaja una sola vez y no se guarda.
 */
export interface OpInputPayload { opId: string; inputId: string; prompt: Line; secret: boolean }
/** resumeFork va en paralelo a resume (StartPull): de quién es si es de otra persona del grupo ("" si es tuya); memberKeys,
 * solo en StartTeamMembers: los nombres de las llaves del grupo; handoff (StartHandoff): cómo ver el agente; back
 * (StartHandoffBack): lo que volvió, con los conflictos. */
export interface OpDonePayload { opId: string; lines: Line[]; resume: string[]; resumeFork?: string[]; memberKeys?: string[];
  handoff?: HandoffStarted; back?: HandoffReturn;
  /** StartWorkspacePair: el código para otro equipo. Es un secreto: solo se enseña, nunca se guarda. */
  secretCode?: string }
export interface OpErrorPayload {
  opId: string;
  lines: Line[];
  /** true si terminó por Cancel o por responder "No". */
  canceled: boolean;
  /** true si conviene pasar al método manual (StartTokenSetup). */
  fallback?: boolean;
  /** El servidor pide la contraseña (o la frase de la llave): se vuelve a conectar y listo. */
  needsPassword?: boolean;
}

export type OpEvent =
  | { type: "op:review"; payload: OpReviewPayload }
  | { type: "op:confirm"; payload: OpConfirmPayload }
  | { type: "op:choose"; payload: OpChoosePayload }
  | { type: "op:open_url"; payload: OpOpenUrlPayload }
  | { type: "op:input"; payload: OpInputPayload }
  | { type: "op:done"; payload: OpDonePayload }
  | { type: "op:error"; payload: OpErrorPayload };

export type OpEventName = OpEvent["type"];
export const OP_EVENT_NAMES: readonly OpEventName[] = ["op:review", "op:confirm", "op:choose", "op:open_url", "op:input", "op:done", "op:error"];
