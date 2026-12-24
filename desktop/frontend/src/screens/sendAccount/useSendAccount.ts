import { useState } from "react";
import type { AuthExportMode, Tool, TokenSetup } from "../../bridge/types";
import { useAuthExportPath, useTokenSetup } from "../../hooks/queries";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { useOperation, type Operation } from "../../hooks/useOperation";
import type { Query } from "../../hooks/useQuery";
import type { AccountRef } from "../../lib/accountChoice";
import type { Destination } from "../../lib/destinations";
import type { Via } from "../types";
import { EMPTY_SEND, exportMode, methodOf, type Method, type SendForm } from "./sendForm";
import { useSendSubmit, type SendSubmit } from "./useSendSubmit";

export interface SendAccountState {
  tool: Tool;
  form: SendForm;
  patch: (p: Partial<SendForm>) => void;
  /** Otra cuenta (y con ella, quizá otra herramienta): la ruta vuelve a la de por defecto. */
  pickAccount: (ref: AccountRef) => void;
  method: Method;
  /** Qué se exporta; null con «Iniciar sesión en el otro equipo». */
  mode: AuthExportMode | null;
  setup: Query<TokenSetup>;
  /** La llave de acceso hace falta y aún no está guardada. */
  needsKey: boolean;
  out: string;
  op: Operation;
  send: SendSubmit;
  /** Dónde va dentro del servidor (con `via: "server"`). */
  place: Destination | undefined;
}

/** Todo el estado de Llevar → Cuenta. Lo escrito se conserva al cambiar de cuenta, de método o de destino. */
export function useSendAccount(choice: AccountChoice, via: Via, place: Destination | undefined): SendAccountState {
  const tool = choice.tool!;
  const { account } = choice;
  const [form, setForm] = useState<SendForm>(EMPTY_SEND);
  const patch = (p: Partial<SendForm>) => setForm((f) => ({ ...f, ...p }));
  const method = methodOf(form, tool.authModes);
  const mode = exportMode(form, tool.authModes);
  const setup = useTokenSetup(tool.id, account, mode === "token");
  const defOut = useAuthExportPath(tool.id, account, mode ?? "creds", mode !== null);
  const out = form.out ?? defOut.data ?? "";
  const op = useOperation();
  const send = useSendSubmit(tool.id, account, form, via, out, place, op);
  const pickAccount = (ref: AccountRef) => { choice.set(ref); patch({ out: null }); };
  const needsKey = mode === "token" && setup.data?.hasToken !== true;
  return { tool, form, patch, pickAccount, method, mode, setup, needsKey, out, op, send, place };
}
