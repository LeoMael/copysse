import type { Account } from "../../bridge/types";
import { ToolLabel } from "../../components/tool/ToolLabel";
import { Card } from "../../components/ui/card";
import { StatusDot } from "../../components/ui/status-dot";
import { accountLabel, accountStatus } from "../../lib/accounts";
import { toolName } from "../../lib/tools";
import { AccountAvatar } from "../accounts/AccountAvatar";
import type { AccountGroup } from "./homeSummary";

/** Cuántas cuentas de cada herramienta se ven en Inicio; el resto, en Mis cuentas. */
const SHOWN = 3;

/**
 * Una cuenta en Inicio: avatar, nombre, comando y el punto de su estado (el texto del estado, para el
 * lector de pantalla y al pasar el ratón). Todo el texto es el nombre del botón.
 */
function AccountItem({ account: a, onOpen }: { account: Account; onOpen: () => void }) {
  const status = accountStatus(a);
  const label = accountLabel(a);
  return (
    <button type="button" onClick={onOpen} title={`${label} · ${status.label}`}
      className="flex w-full items-center gap-3 px-4 py-2.5 text-left transition-colors focus-visible:-outline-offset-2 hover:bg-surface-muted/70">
      <AccountAvatar account={a} size="sm" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-[13px] font-medium leading-5">{label}</span>
        <code className="truncate text-xs leading-5 text-muted-foreground">{a.command}</code>
      </span>
      <StatusDot tone={status.tone} className="size-2.5" />
      <span className="sr-only">, {status.label}</span>
    </button>
  );
}

interface Props {
  group: AccountGroup;
  onOpen: (a: Account) => void;
  onMore: () => void;
}

/** Las cuentas de una herramienta en Inicio, compactas: las primeras y «y N más». */
export function AccountGroupCard({ group: { tool, accounts }, onOpen, onMore }: Props) {
  const rest = accounts.length - SHOWN;
  const name = toolName(tool.id, tool.name);
  return (
    <Card className="flex h-full flex-col overflow-hidden">
      <header className="flex items-center justify-between gap-2 border-b border-border px-4 py-2.5">
        <ToolLabel tool={tool} size="sm" nameClassName="text-[13px] font-semibold" />
        <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{accounts.length}</span>
      </header>
      <ul className="flex flex-col divide-y divide-border" aria-label={`Cuentas de ${name}`}>
        {accounts.slice(0, SHOWN).map((a) => <li key={a.name}><AccountItem account={a} onOpen={() => onOpen(a)} /></li>)}
      </ul>
      {rest > 0 && (
        <button type="button" onClick={onMore}
          className="mt-auto border-t border-border px-4 py-2 text-left text-xs font-medium text-primary-text hover:bg-surface-muted/70">
          y {rest} más de {name}
        </button>
      )}
    </Card>
  );
}
