import { Plus } from "lucide-react";
import { useState } from "react";
import type { Account } from "../../bridge/types";
import { EmptyState } from "../../components/EmptyState";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { Skeleton } from "../../components/Skeleton";
import { ToolAccountPicker } from "../../components/ToolAccountPicker";
import { useOperation } from "../../hooks/useOperation";
import { useToolAccount } from "../../hooks/useToolAccount";
import type { WizardProps } from "../types";
import { AccountCard } from "./AccountCard";
import { AddAccountWizard } from "./AddAccountWizard";
import { RemoveAccountDialog } from "./RemoveAccountDialog";

export function AccountsScreen({ tool, onNavigate }: WizardProps) {
  const ta = useToolAccount("accounts", { tool });
  const op = useOperation();
  const [adding, setAdding] = useState(false);
  const [removing, setRemoving] = useState<Account | null>(null);
  const toolId = ta.tool?.id ?? "";
  const toolName = ta.tool?.name ?? toolId;
  if (adding) {
    return <AddAccountWizard tool={toolId} toolName={toolName} accounts={ta.accounts} onNavigate={onNavigate} onDone={() => { setAdding(false); ta.reloadAccounts(); }} />;
  }
  const remove = (name: string, logout: boolean) => { setRemoving(null); void op.run((b) => b.StartRemoveAccount(toolId, name, logout)); };

  return (
    <div className="screen">
      <header className="screen-head">
        <h1>Mis cuentas</h1>
        <button type="button" className="btn btn-primary" disabled={!toolId} onClick={() => setAdding(true)}>
          <Plus size={16} aria-hidden="true" /> Añadir cuenta
        </button>
      </header>
      <p className="muted">Puedes tener varias cuentas de {toolName} en este equipo y elegir cuál se abre por defecto.</p>
      <div className="toolbar"><ToolAccountPicker ta={ta} cap="accounts" withAccount={false} /></div>
      <ErrorNote message={ta.toolsError} />
      {!ta.tool && !ta.toolsError && <Skeleton rows={2} />}
      {ta.tool && ta.accounts.length === 0 && (
        <EmptyState title="Todavía no hay cuentas." action={<button type="button" className="btn btn-primary" onClick={() => setAdding(true)}>Añadir cuenta</button>} />
      )}
      <ul className="account-cards" aria-label="Cuentas">
        {ta.accounts.map((a) => (
          <AccountCard key={a.name} account={a} toolName={toolName}
            onUse={() => void op.run((b) => b.StartUseAccount(toolId, a.name))}
            onSend={() => onNavigate({ screen: "sendAccount", tool: toolId, account: a.name })}
            onRemove={() => setRemoving(a)} />
        ))}
      </ul>
      {removing && <RemoveAccountDialog account={removing} onSubmit={(logout) => remove(removing.name, logout)} onClose={() => setRemoving(null)} />}
      <OpDialog title="Mis cuentas" op={op} onClosed={ta.reloadAccounts} />
    </div>
  );
}
