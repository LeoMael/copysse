import { Plus } from "lucide-react";
import type { Account, Tool } from "../../bridge/types";
import { ExperimentalBadge } from "../../components/ExperimentalBadge";
import { ToolIcon } from "../../components/tool/ToolIcon";
import { Button } from "../../components/ui/button";
import { Card } from "../../components/ui/card";
import { countText } from "../../lib/format";
import { toolName } from "../../lib/tools";
import { AccountCard } from "./AccountCard";
import { AccountRow } from "./AccountRow";
import type { AccountCaps } from "./accountView";
import { ToolSectionBody } from "./ToolSectionBody";
import type { AccountHandlers } from "./useAccountItem";
import type { AccountsView } from "./ViewToggle";

interface Props {
  tool: Tool;
  accounts: Account[];
  loading: boolean;
  onAdd: () => void;
  handlersFor: (a: Account) => AccountHandlers;
  view: AccountsView;
}

const AGY_NOTE = "Cada cuenta adicional tiene su propio inicio de sesión de Google (Antigravity CLI 1.5.16+). La principal sigue siendo la sesión habitual de Antigravity.";

/** Las cuentas de una herramienta: cabecera con su identidad y «Añadir», y una fila (o tarjeta) por cuenta. */
export function ToolSection({ tool, accounts, loading, onAdd, handlersFor, view }: Props) {
  const name = toolName(tool.id, tool.name);
  const Item = view === "cards" ? AccountCard : AccountRow;
  const caps: AccountCaps = { auth: tool.caps.auth, login: tool.caps.login, liveCheck: tool.caps.auth && tool.caps.liveCheck };
  // La principal de Antigravity es su sesión habitual: copysse no inicia sesión en ella.
  const capsOf = (a: Account): AccountCaps => ({ ...caps, login: caps.login && !(tool.id === "agy" && a.main) });
  return (
    <section aria-label={name}>
      <Card className="overflow-hidden">
        <header className="flex flex-wrap items-center justify-between gap-3 border-b border-border px-4 py-3">
          <div className="flex min-w-0 flex-col gap-1">
            <div className="flex min-w-0 flex-wrap items-center gap-2.5">
              <ToolIcon tool={tool.id} name={tool.name} />
              <h2 className="text-[0.9375rem] font-semibold leading-6 tracking-[-0.01em]">{name}</h2>
              {tool.experimental && <ExperimentalBadge />}
              {!loading && <span className="text-[0.8125rem] text-muted-foreground">{countText(accounts.length, "cuenta", "cuentas")}</span>}
            </div>
            {tool.id === "agy" && <p className="max-w-3xl text-[0.78125rem] leading-5 text-muted-foreground">{AGY_NOTE}</p>}
          </div>
          <Button size="sm" onClick={onAdd} aria-label={`Añadir cuenta de ${name}`}><Plus aria-hidden="true" />Añadir</Button>
        </header>
        <ToolSectionBody name={name} count={accounts.length} loading={loading} onAdd={onAdd} view={view}>
          {accounts.map((a) => <Item key={`${a.tool}:${a.name}`} account={a} caps={capsOf(a)} handlers={handlersFor(a)} />)}
        </ToolSectionBody>
      </Card>
    </section>
  );
}
