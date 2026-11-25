import { useState } from "react";
import type { AuthExportMode, Tool, TokenSetup } from "../../bridge/types";
import { useAuthExportPath, useTokenSetup } from "../../hooks/queries";
import { defaultServer, useServers } from "../../hooks/serverQueries";
import type { Server } from "../../bridge/serverTypes";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { useOperation, type Operation } from "../../hooks/useOperation";
import type { Query } from "../../hooks/useQuery";
import type { AccountRef } from "../../lib/accountChoice";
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
  /** Tu servidor (el de por defecto), si hay uno: se puede entregar por él. */
  server: Server | undefined;
}

/**
 * Todo el estado de «Llevar mi cuenta». Lo escrito se conserva al cambiar de cuenta o de método. Con
 * `via: "server"` (desde Mi servidor) empieza en la entrega por el servidor.
 */
export function useSendAccount(choice: AccountChoice, via?: "server"): SendAccountState {
  const tool = choice.tool!;
  const { account } = choice;
  const [raw, setForm] = useState<SendForm>(() => ({ ...EMPTY_SEND, via: via ?? "file" }));
  const server = defaultServer(useServers().data);
  // Sin servidor (o mientras se sabe si lo hay), la entrega por el servidor no se ofrece: archivo cifrado.
  const form = server || raw.via !== "server" ? raw : { ...raw, via: "file" as const };
  const patch = (p: Partial<SendForm>) => setForm((f) => ({ ...f, ...p }));
  const method = methodOf(form, tool.authModes);
  const mode = exportMode(form, tool.authModes);
  const setup = useTokenSetup(tool.id, account, mode === "token");
  const defOut = useAuthExportPath(tool.id, account, mode ?? "creds", mode !== null);
  const out = form.out ?? defOut.data ?? "";
  const op = useOperation();
  const send = useSendSubmit(tool.id, account, form, out, server?.name ?? "", op);
  const pickAccount = (ref: AccountRef) => { choice.set(ref); patch({ out: null }); };
  const needsKey = mode === "token" && setup.data?.hasToken !== true;
  return { tool, form, patch, pickAccount, method, mode, setup, needsKey, out, op, send, server };
}
