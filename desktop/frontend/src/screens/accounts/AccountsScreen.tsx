import { Plus } from "lucide-react";
import { useState } from "react";
import { ErrorNote } from "../../components/ErrorNote";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { useAllAccounts, useTools } from "../../hooks/queries";
import { useStoredChoice } from "../../hooks/useStoredChoice";
import { usable } from "../../lib/tools";
import type { WizardProps } from "../types";
import { AccountDialogs } from "./AccountDialogs";
import { AddAccountsPanel } from "./AddAccountsPanel";
import { NoAccountTools } from "./NoAccountTools";
import { ToolFilter } from "./ToolFilter";
import { ToolSection } from "./ToolSection";
import { useAccountActions } from "./useAccountOps";
import { ACCOUNTS_VIEWS, ViewToggle } from "./ViewToggle";

/**
 * Mis cuentas: todas las herramientas con soporte de cuentas a la vez, agrupadas por herramienta, con
 * filtro rápido opcional y «Añadir» en cada una.
 */
export function AccountsScreen({ tool, onNavigate }: WizardProps) {
  const toolsQuery = useTools();
  const accQuery = useAllAccounts();
  const accountTools = (toolsQuery.data ?? []).filter((t) => usable(t, "accounts"));
  const accounts = accQuery.data ?? [];
  // Desde Inicio («y 2 más de Codex» o una cuenta) se abre filtrada por su herramienta.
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
    <Page size="full">
      <PageHeader title="Mis cuentas" description="Todas tus cuentas en este equipo, agrupadas por herramienta."
        actions={<Button variant="primary" disabled={accountTools.length === 0 || adding !== null} onClick={() => openAdd()}><Plus aria-hidden="true" /> Añadir cuentas</Button>} />
      {toolsQuery.error && <ErrorNote message={toolsQuery.error} todo="revisa el Diagnóstico y vuelve a intentarlo." />}
      {toolsQuery.loading ? (
        <div className="flex flex-col gap-4" role="status" aria-label="Cargando herramientas…">
          {[0, 1].map((i) => <Skeleton key={i} className="h-40" />)}
        </div>
      ) : accountTools.length === 0 ? (
        !toolsQuery.error && <NoAccountTools onDoctor={() => onNavigate({ screen: "doctor" })} />
      ) : (
        <div className="flex flex-col gap-5">
          <div className="flex flex-wrap items-center justify-between gap-3">
            {accountTools.length > 1 ? <ToolFilter tools={accountTools} accounts={accounts} filter={activeFilter} onFilter={setFilter} /> : <span />}
            <ViewToggle view={view} onView={setView} />
          </div>
          {adding && <AddAccountsPanel key={adding.seq} tools={accountTools} initialTool={adding.tool} accounts={accounts} onClose={() => setAdding(null)} />}
          {visibleTools.map((t) => (
            <ToolSection key={t.id} tool={t} accounts={accounts.filter((a) => a.tool === t.id)} loading={accQuery.loading}
              onAdd={() => openAdd(t.id)} handlersFor={actions.handlersFor} view={view} />
          ))}
        </div>
      )}
      <AccountDialogs pending={actions.pending} close={actions.close} ops={actions.ops} />
    </Page>
  );
}
