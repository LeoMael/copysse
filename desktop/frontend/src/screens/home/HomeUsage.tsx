import { AccountName } from "../../components/account/AccountName";
import { UsageMeters } from "../../components/account/UsageMeters";
import { ErrorNote } from "../../components/ErrorNote";
import { SectionHeader } from "../../components/shell/SectionHeader";
import { ToolIcon } from "../../components/tool/ToolIcon";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { useAccountsUsage, useAllAccounts, useTools } from "../../hooks/queries";
import { accountOf } from "../../lib/accounts";
import { toolNameIn } from "../../lib/tools";
import type { Navigate } from "../types";

/**
 * «Lo que te queda»: cuánto le queda a cada cuenta en sus límites (5 h, semana…) y cuándo se renueva. Primero las que
 * tienen dato; las de herramientas que no lo apuntan no salen. Si ninguna lo apunta, la sección no aparece.
 */
export function HomeUsage({ onNavigate }: { onNavigate: Navigate }) {
  const usage = useAccountsUsage();
  const accounts = useAllAccounts().data;
  const tools = useTools().data;
  const list = (usage.data ?? []).filter((u) => u.state !== "unsupported");
  const shown = [...list.filter((u) => u.state === "ok"), ...list.filter((u) => u.state !== "ok")];
  if (usage.data && shown.length === 0) return null;
  return (
    <section aria-label="Lo que te queda" className="flex flex-col gap-3">
      <SectionHeader title="Lo que te queda" description="De cada cuenta, según lo último que apuntó su herramienta.">
        <Button size="sm" variant="link" className="px-0" onClick={() => onNavigate({ screen: "manage", tab: "accounts" })}>Ir a Cuentas</Button>
      </SectionHeader>
      <ErrorNote message={usage.error} todo="mira el diagnóstico en Este equipo." />
      {usage.loading && <Skeleton className="h-24" role="status" aria-label="Cargando lo que queda…" />}
      {shown.length > 0 && (
        <ul className="grid gap-3 grid-cols-[repeat(auto-fill,minmax(17rem,1fr))]">
          {shown.map((u) => {
            const toolName = toolNameIn(tools, u.tool);
            return (
              <li key={`${u.tool}/${u.name}`} className="flex min-w-0 flex-col gap-3 rounded-lg border border-border bg-surface p-4 shadow-xs">
                <div className="flex min-w-0 items-center gap-2.5">
                  <ToolIcon tool={u.tool} name={toolName} size="sm" />
                  <span className="flex min-w-0 flex-col">
                    <AccountName account={accountOf(accounts, u.tool, u.name)} className="text-sm" />
                    <span className="truncate text-xs text-muted-foreground">{toolName}{u.plan && ` · plan ${u.plan}`}</span>
                  </span>
                </div>
                <UsageMeters usage={u} />
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}
