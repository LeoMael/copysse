import { Plus } from "lucide-react";
import { useState } from "react";
import { ErrorNote } from "../../components/ErrorNote";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { useAllAccounts, useTools } from "../../hooks/queries";
import { useStoredChoice } from "../../hooks/useStoredChoice";
import { cn } from "../../lib/cn";
import { usable } from "../../lib/tools";
import type { ScreenProps } from "../types";
import { AccountDialogs } from "./AccountDialogs";
import { AddAccountsPanel } from "./AddAccountsPanel";
import { NoAccountTools } from "./NoAccountTools";
import { ToolFilter } from "./ToolFilter";
import { ToolSection } from "./ToolSection";
import { useAccountActions } from "./useAccountOps";
import { ACCOUNTS_VIEWS, ViewToggle } from "./ViewToggle";

/** Una columna por herramienta si caben; sin huecos: las que sobran en la última fila se ensanchan. */
function columns(n: number): string {
  if (n < 2) return "";
  if (n === 2) return "@min-[74rem]:grid-cols-2";
  if (n === 3) return "@min-[74rem]:grid-cols-2 @min-[74rem]:*:last:col-span-full @min-[118rem]:grid-cols-3 @min-[118rem]:*:last:col-span-1";
  return "@min-[74rem]:grid-cols-2 @min-[74rem]:*:last:odd:col-span-full";
}

/**
 * Gestión → Cuentas: todas las herramientas con soporte de cuentas a la vez, agrupadas por herramienta, con
 * filtro rápido opcional y «Añadir» en cada una.
 */
export function AccountsPanel({ tool, onNavigate }: ScreenProps) {
  const toolsQuery = useTools();
  const accQuery = useAllAccounts();
  const accountTools = (toolsQuery.data ?? []).filter((t) => usable(t, "accounts"));
  const accounts = accQuery.data ?? [];
  // Se abre filtrada por la herramienta con la que se llegó.
  const [filter, setFilter] = useState(tool ?? "all");
  const [adding, setAdding] = useState<{ tool: string; seq: number } | null>(null);
  const actions = useAccountActions(onNavigate);
  const [view, setView] = useStoredChoice("copysse.accounts.view", ACCOUNTS_VIEWS, "list");

  const openAdd = (preferred?: string) => {
    const pick = preferred || (filter !== "all" ? filter : tool) || accountTools[0]?.id || "";
    setAdding((prev) => ({ tool: pick, seq: (prev?.seq ?? 0) + 1 }));
  };
  const activeFilter = filter !== "all" && accountTools.some((t) => t.id === filter) ? filter : "all";
  const visibleTools = activeFilter === "all" ? accountTools : accountTools.filter((t) => t.id === activeFilter);

  return (
    <div className="flex flex-col gap-5">
      {toolsQuery.error && <ErrorNote message={toolsQuery.error} todo="mira el diagnóstico en Este equipo y vuelve a intentarlo." />}
      {toolsQuery.loading ? (
        <div className="flex flex-col gap-4" role="status" aria-label="Cargando herramientas…">
          {[0, 1].map((i) => <Skeleton key={i} className="h-40" />)}
        </div>
      ) : accountTools.length === 0 ? (
        !toolsQuery.error && <NoAccountTools onDoctor={() => onNavigate({ screen: "device" })} />
      ) : (
        <div className="flex flex-col gap-5">
          <div className="flex flex-wrap items-center justify-between gap-3">
            {accountTools.length > 1 ? <ToolFilter tools={accountTools} accounts={accounts} filter={activeFilter} onFilter={setFilter} /> : <span />}
            <div className="flex flex-wrap items-center gap-2">
              <ViewToggle view={view} onView={setView} />
              <Button variant="primary" disabled={adding !== null} onClick={() => openAdd()}><Plus aria-hidden="true" /> Añadir cuentas</Button>
            </div>
          </div>
          {adding && <AddAccountsPanel key={adding.seq} tools={accountTools} initialTool={adding.tool} accounts={accounts} onClose={() => setAdding(null)} />}
          <div className="@container">
            <div className={cn("grid items-start gap-5", columns(visibleTools.length))}>
              {visibleTools.map((t) => (
                <ToolSection key={t.id} tool={t} accounts={accounts.filter((a) => a.tool === t.id)} loading={accQuery.loading}
                  onAdd={() => openAdd(t.id)} handlersFor={actions.handlersFor} view={view} />
              ))}
            </div>
          </div>
        </div>
      )}
      <AccountDialogs pending={actions.pending} close={actions.close} ops={actions.ops} />
    </div>
  );
}
