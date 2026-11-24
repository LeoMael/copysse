import { Users } from "lucide-react";
import { EmptyState } from "../../components/EmptyState";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { useAllAccounts, useTools } from "../../hooks/queries";
import { usable } from "../../lib/tools";
import type { Navigate } from "../types";
import { AccountGroupCard } from "./AccountGroupCard";
import { accountGroups } from "./homeSummary";

/**
 * «Tus cuentas» en Inicio: las cuentas de cada herramienta, compactas y en columnas. Pulsar una lleva a
 * Mis cuentas; ahí están sus acciones.
 */
export function HomeAccounts({ onNavigate }: { onNavigate: Navigate }) {
  const tools = useTools().data;
  const accounts = useAllAccounts().data;
  const goAccounts = (tool?: string, account?: string) => onNavigate({ screen: "accounts", tool, account });
  if (!tools || !accounts) {
    return <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3" role="status" aria-label="Cargando cuentas…">{[0, 1, 2].map((i) => <Skeleton key={i} className="h-36" />)}</div>;
  }
  if (!tools.some((t) => usable(t, "accounts"))) {
    return <p className="text-[13px] text-muted-foreground">Ninguna herramienta de este equipo permite tener varias cuentas.</p>;
  }
  const groups = accountGroups(tools, accounts);
  if (groups.length === 0) {
    return (
      <EmptyState icon={<Users />} title="Todavía no hay cuentas."
        action={<Button size="sm" variant="primary" onClick={() => goAccounts()}>Ir a Mis cuentas</Button>}>
        En Mis cuentas puedes añadirlas, cada una con su comando.
      </EmptyState>
    );
  }
  return (
    <ul className="grid grid-cols-[repeat(auto-fit,minmax(240px,1fr))] gap-3">
      {groups.map((g) => (
        <li key={g.tool.id}>
          <AccountGroupCard group={g} onOpen={(a) => goAccounts(a.tool, a.name)} onMore={() => goAccounts(g.tool.id)} />
        </li>
      ))}
    </ul>
  );
}
