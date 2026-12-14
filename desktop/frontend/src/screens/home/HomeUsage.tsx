import { RefreshCw } from "lucide-react";
import { AccountName } from "../../components/account/AccountName";
import { AccountUsageView } from "../../components/account/AccountUsageView";
import { ErrorNote } from "../../components/ErrorNote";
import { SectionHeader } from "../../components/shell/SectionHeader";
import { ToolIcon } from "../../components/tool/ToolIcon";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { useAccountsUsage, useAllAccounts, useTools } from "../../hooks/queries";
import { accountLabel, accountOf } from "../../lib/accounts";
import { askAllLive } from "../../lib/liveUsage";
import { toolNameIn } from "../../lib/tools";
import type { Navigate } from "../types";

/**
 * «Lo que te queda»: cuánto le queda a cada cuenta en sus límites (5 h, semana…) y cuándo se renueva. «Consultar todas»
 * pregunta lo real a las que se puede (Claude, Codex, Antigravity). Primero las que
 * tienen dato y luego las que se preguntan en vivo (Antigravity); las de herramientas que ni lo apuntan ni se les puede
 * preguntar no salen. Si no queda ninguna, la sección no aparece.
 */
export function HomeUsage({ onNavigate }: { onNavigate: Navigate }) {
  const usage = useAccountsUsage();
  const accounts = useAllAccounts().data;
  const tools = useTools().data;
  const list = (usage.data ?? []).filter((u) => u.state !== "unsupported");
  // Primero las que tienen dato, luego las que se preguntan en vivo y al final las que aún no tienen.
  const rank = { ok: 0, live: 1 } as Record<string, number>;
  const shown = [...list].sort((a, b) => (rank[a.state] ?? 2) - (rank[b.state] ?? 2));
  const canAsk = shown.some((u) => u.state === "live" || u.canProbe);
  if (usage.data && shown.length === 0) return null;
  return (
    <section aria-label="Lo que te queda" className="flex flex-col gap-3">
      <SectionHeader title="Lo que te queda" description="De cada cuenta: lo último que apuntó su herramienta (puede ir atrasado) o lo que diga su servidor al consultarle.">
        {canAsk && (
          <Button size="sm" variant="secondary" onClick={askAllLive} aria-label="Consultar ahora lo que le queda a cada cuenta">
            <RefreshCw aria-hidden="true" /> Consultar todas
          </Button>
        )}
        <Button size="sm" variant="link" className="px-0" onClick={() => onNavigate({ screen: "manage", tab: "accounts" })}>Ir a Cuentas</Button>
      </SectionHeader>
      <ErrorNote message={usage.error} todo="mira el diagnóstico en Este equipo." />
      {usage.loading && <Skeleton className="h-24" role="status" aria-label="Cargando lo que queda…" />}
      {shown.length > 0 && (
        <ul className="grid gap-3 grid-cols-[repeat(auto-fit,minmax(17rem,1fr))]">
          {shown.map((u) => {
            const toolName = toolNameIn(tools, u.tool);
            const account = accountOf(accounts, u.tool, u.name);
            return (
              <li key={`${u.tool}/${u.name}`} className="flex min-w-0 flex-col gap-3 rounded-lg border border-border bg-surface p-4 shadow-xs">
                <div className="flex min-w-0 items-center gap-2.5">
                  <ToolIcon tool={u.tool} name={toolName} size="sm" />
                  <span className="flex min-w-0 flex-col">
                    <AccountName account={account} className="text-sm" />
                    <span className="truncate text-xs text-muted-foreground">{toolName}{u.plan && ` · plan ${u.plan}`}</span>
                  </span>
                </div>
                <AccountUsageView usage={u} who={accountLabel(account)} />
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}
