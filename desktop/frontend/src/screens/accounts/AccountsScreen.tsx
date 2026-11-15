import { Plus, Users } from "lucide-react";
import { useState } from "react";
import { useBridge } from "../../bridge/context";
import { errorMessage } from "../../bridge/errors";
import type { Account } from "../../bridge/types";
import { EmptyState } from "../../components/EmptyState";
import { useToasts } from "../../components/toasts/ToastProvider";
import { OpDialog } from "../../components/op/OpDialog";
import { Page, PageHeader } from "../../components/shell/PageHeader";
import { ToolGate } from "../../components/ToolGate";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { useOperation } from "../../hooks/useOperation";
import { useToolAccount, type ToolAccount } from "../../hooks/useToolAccount";
import { accountLabel } from "../../lib/accounts";
import type { Navigate, WizardProps } from "../types";
import { AccountCard, type AccountCaps } from "./AccountCard";
import { AddAccountsPanel } from "./AddAccountsPanel";
import { DetailsDialog } from "./DetailsDialog";
import { LiveCheckDialog } from "./LiveCheckDialog";
import { LoginDialog } from "./LoginDialog";
import { RemoveAccountDialog } from "./RemoveAccountDialog";

type Pending = { kind: "remove" | "details" | "live"; account: Account } | null;

function useAccountOps(toolId: string) {
  const op = useOperation();
  const loginOp = useOperation();
  const liveOp = useOperation();
  const [loggingIn, setLoggingIn] = useState<Account | null>(null);
  const [title, setTitle] = useState("Mis cuentas");
  return {
    op, loginOp, liveOp, loggingIn, title,
    use: (a: Account) => { setTitle(`Usar ${accountLabel(a)} por defecto`); void op.run((b) => b.StartUseAccount(toolId, a.name)); },
    remove: (a: Account, logout: boolean) => { setTitle(`Quitar ${accountLabel(a)}`); void op.run((b) => b.StartRemoveAccount(toolId, a.name, logout)); },
    login: (a: Account) => { setLoggingIn(a); void loginOp.run((b) => b.StartAccountLogin(toolId, a.name)); },
    live: (a: Account) => void liveOp.run((b) => b.StartLiveCheck(toolId, a.name)),
  };
}

/**
 * «Volver a copiar mi sesión»: abre directamente el selector del archivo de la cuenta y lleva a «Traer mi
 * cuenta» con esa cuenta (y el archivo, si se eligió uno; si no, para soltarlo allí).
 */
function useRecopy(toolId: string, onNavigate: Navigate) {
  const bridge = useBridge();
  const toast = useToasts();
  return (a: Account) =>
    bridge.PickFile("Abrir el archivo de tu cuenta", "*.copysse-auth").then(
      (path) => onNavigate({ screen: "receiveAccount", tool: toolId, account: a.name, ...(path ? { path } : {}) }),
      (e: unknown) => toast("error", errorMessage(e)),
    );
}

function AccountsBody({ ta, adding, setAdding, onNavigate }: { ta: ToolAccount; adding: boolean; setAdding: (v: boolean) => void; onNavigate: Navigate }) {
  const toolId = ta.tool?.id ?? "";
  const tc = ta.tool?.caps;
  const caps: AccountCaps = { auth: tc?.auth ?? false, login: (tc?.auth && tc.login) ?? false, liveCheck: (tc?.auth && tc.liveCheck) ?? false };
  const ops = useAccountOps(toolId);
  const recopy = useRecopy(toolId, onNavigate);
  const [pending, setPending] = useState<Pending>(null);
  const close = () => setPending(null);
  const actionsFor = (a: Account) => ({
    login: () => ops.login(a), use: () => ops.use(a), liveCheck: () => setPending({ kind: "live", account: a }),
    send: () => onNavigate({ screen: "sendAccount", tool: toolId, account: a.name }),
    receive: () => onNavigate({ screen: "receiveAccount", tool: toolId, account: a.name }),
    recopy: () => recopy(a),
    details: () => setPending({ kind: "details", account: a }),
    remove: a.main ? null : () => setPending({ kind: "remove", account: a }),
  });
  return (
    <div className="flex flex-col gap-5">
      {adding && <AddAccountsPanel tool={toolId} toolName={ta.tool?.name ?? toolId} accounts={ta.accounts} onClose={() => setAdding(false)} />}
      {ta.accountsLoading && <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3" role="status" aria-label="Cargando cuentas…">{[0, 1, 2].map((i) => <Skeleton key={i} className="h-36" />)}</div>}
      {!ta.accountsLoading && ta.accounts.length === 0 && !adding && (
        <EmptyState icon={<Users />} title="Todavía no hay cuentas." action={<Button variant="primary" onClick={() => setAdding(true)}>Añadir cuentas</Button>} />
      )}
      <ul className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3" aria-label="Cuentas">
        {ta.accounts.map((a) => <AccountCard key={a.name} account={a} caps={caps} actions={actionsFor(a)} />)}
      </ul>
      {pending?.kind === "remove" && <RemoveAccountDialog account={pending.account} onClose={close} onSubmit={(logout) => { close(); ops.remove(pending.account, logout); }} />}
      {pending?.kind === "live" && <LiveCheckDialog account={pending.account} onClose={close} onConfirm={() => { close(); ops.live(pending.account); }} />}
      {pending?.kind === "details" && <DetailsDialog account={pending.account} onClose={close} />}
      <OpDialog title={ops.title} op={ops.op} />
      <LoginDialog op={ops.loginOp} account={ops.loggingIn} />
      <OpDialog title="Comprobar de verdad" op={ops.liveOp} />
    </div>
  );
}

/** Mis cuentas: tarjetas con la acción que toca en cada una y el resto en «…». */
export function AccountsScreen({ tool, onNavigate }: WizardProps) {
  const ta = useToolAccount("accounts", { tool });
  const [adding, setAdding] = useState(false);
  return (
    <Page wide>
      <PageHeader title="Mis cuentas" description={`Varias cuentas de ${ta.selected?.name ?? "tu herramienta"} en este equipo; elige cuál se abre por defecto.`}
        actions={<Button variant="primary" disabled={!ta.tool || adding} onClick={() => setAdding(true)}><Plus aria-hidden="true" /> Añadir cuentas</Button>} />
      <ToolGate ta={ta} cap="accounts" what="tener varias cuentas" onTool={(id) => onNavigate({ screen: "accounts", tool: id })}>
        <AccountsBody ta={ta} adding={adding} setAdding={setAdding} onNavigate={onNavigate} />
      </ToolGate>
    </Page>
  );
}
