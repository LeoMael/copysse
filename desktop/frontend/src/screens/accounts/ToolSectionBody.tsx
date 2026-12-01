import { Plus, UserPlus, Users } from "lucide-react";
import type { ReactNode } from "react";
import { EmptyState } from "../../components/EmptyState";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import type { AccountsView } from "./ViewToggle";

interface Props {
  /** Nombre visible de la herramienta. */
  name: string;
  count: number;
  loading: boolean;
  onAdd: () => void;
  /** Las filas (o tarjetas) de las cuentas. */
  children: ReactNode;
  view: AccountsView;
}

function LoadingRows({ name }: { name: string }) {
  return (
    <div className="flex flex-col divide-y divide-border" role="status" aria-label={`Cargando cuentas de ${name}…`}>
      {[0, 1].map((i) => (
        <div key={i} className="flex items-center gap-3 px-4 py-3.5">
          <Skeleton className="size-9 rounded-full" />
          <div className="flex flex-1 flex-col gap-1.5"><Skeleton className="h-3.5 w-48" /><Skeleton className="h-3 w-32" /></div>
          <Skeleton className="h-8 w-32" />
        </div>
      ))}
    </div>
  );
}

/** Sin ninguna cuenta: qué es y cómo añadir la primera. */
function NoAccounts({ name, onAdd }: { name: string; onAdd: () => void }) {
  return (
    <EmptyState bare icon={<Users />} title={`Todavía no hay cuentas de ${name}.`}
      action={<Button size="sm" variant="primary" onClick={onAdd}><Plus aria-hidden="true" />Añadir cuentas</Button>}>
      Cada cuenta tiene su propio inicio de sesión y su comando para abrirla.
    </EmptyState>
  );
}

/** Solo la principal: una línea que explica para qué sirve añadir otra (el botón está en la cabecera). */
function OnlyMain({ name }: { name: string }) {
  return (
    <p className="flex items-center gap-2 border-t border-dashed border-border bg-surface-muted/40 px-4 py-2.5 text-[0.8125rem] text-muted-foreground">
      <UserPlus className="size-4 shrink-0" aria-hidden="true" />
      Solo tienes la principal. Añade otra para usar dos cuentas de {name} en este equipo, cada una con su comando.
    </p>
  );
}

const ROWS = "@container divide-y divide-border";
// Tarjetas de ancho mínimo fijo; las de una misma fila miden lo mismo (stretch).
const CARDS = "grid grid-cols-[repeat(auto-fill,minmax(17.5rem,1fr))] gap-3 bg-surface-muted/40 p-4";

/** El cuerpo de una sección de Gestión → Cuentas: cargando, sin cuentas o la lista (con la pista si solo hay una). */
export function ToolSectionBody({ name, count, loading, onAdd, children, view }: Props) {
  if (loading) return <LoadingRows name={name} />;
  if (count === 0) return <NoAccounts name={name} onAdd={onAdd} />;
  return (
    <>
      <ul className={view === "cards" ? CARDS : ROWS} aria-label={`Cuentas de ${name}`}>{children}</ul>
      {count === 1 && <OnlyMain name={name} />}
    </>
  );
}
