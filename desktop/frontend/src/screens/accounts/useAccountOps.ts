import { useState } from "react";
import { useBridge } from "../../bridge/context";
import { errorMessage } from "../../bridge/errors";
import type { Account } from "../../bridge/types";
import { useToasts } from "../../components/toasts/ToastProvider";
import { useOperation } from "../../hooks/useOperation";
import { accountLabel } from "../../lib/accounts";
import type { Navigate } from "../types";
import type { Pending } from "./AccountDialogs";
import type { AccountHandlers } from "./useAccountItem";

/** Las operaciones de Gestión → Cuentas: usar por defecto y quitar (un diálogo), iniciar sesión y comprobar. */
export function useAccountOps() {
  const op = useOperation();
  const loginOp = useOperation();
  const liveOp = useOperation();
  const [loggingIn, setLoggingIn] = useState<Account | null>(null);
  const [title, setTitle] = useState("Cuentas");
  return {
    op, loginOp, liveOp, loggingIn, title,
    use: (a: Account) => { setTitle(`Usar ${accountLabel(a)} por defecto`); void op.run((b) => b.StartUseAccount(a.tool, a.name)); },
    remove: (a: Account, logout: boolean) => { setTitle(`Quitar ${accountLabel(a)}`); void op.run((b) => b.StartRemoveAccount(a.tool, a.name, logout)); },
    login: (a: Account) => { setLoggingIn(a); void loginOp.run((b) => b.StartAccountLogin(a.tool, a.name)); },
    live: (a: Account) => void liveOp.run((b) => b.StartLiveCheck(a.tool, a.name)),
  };
}

export type AccountOps = ReturnType<typeof useAccountOps>;

/**
 * «Volver a copiar mi sesión»: abre directamente el selector del archivo de la cuenta y lleva a «Traer» con esa cuenta (y el archivo, si se eligió uno; si no, para soltarlo allí).
 */
export function useRecopy(onNavigate: Navigate) {
  const bridge = useBridge();
  const toast = useToasts();
  return (a: Account) =>
    bridge.PickFile("Abrir el archivo de tu cuenta", "*.copysse-auth").then(
      (path) => onNavigate({ screen: "receive", tab: "file", what: "account", tool: a.tool, account: a.name, ...(path ? { path } : {}) }),
      (e: unknown) => toast("error", errorMessage(e)),
    );
}

/**
 * Todo lo que se puede hacer con las cuentas de Gestión → Cuentas: las operaciones, el diálogo pendiente
 * (quitar, comprobar, detalles) y, para cada cuenta, sus acciones (las mismas en lista y en tarjetas).
 */
export function useAccountActions(onNavigate: Navigate) {
  const ops = useAccountOps();
  const recopy = useRecopy(onNavigate);
  const [pending, setPending] = useState<Pending>(null);
  const handlersFor = (a: Account): AccountHandlers => ({
    login: () => ops.login(a), use: () => ops.use(a), liveCheck: () => setPending({ kind: "live", account: a }),
    send: () => onNavigate({ screen: "send", what: "account", tool: a.tool, account: a.name }),
    receive: () => onNavigate({ screen: "receive", tab: "file", what: "account", tool: a.tool, account: a.name }),
    recopy: () => void recopy(a), details: () => setPending({ kind: "details", account: a }),
    remove: a.main ? null : () => setPending({ kind: "remove", account: a }),
  });
  return { ops, pending, close: () => setPending(null), handlersFor };
}
