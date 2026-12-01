import { Ban } from "lucide-react";
import type { ReactNode } from "react";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { EmptyState } from "../EmptyState";
import { ErrorNote } from "../ErrorNote";
import { Skeleton } from "../ui/skeleton";

interface Props {
  choice: AccountChoice;
  /** Qué no se puede hacer, en una frase ("llevar la cuenta a otro equipo"). */
  what: string;
  children: ReactNode;
}

/**
 * Enseña la pantalla cuando hay alguna cuenta con la que hacerlo. Mientras se carga, un esqueleto (nunca
 * bloquea); si ninguna herramienta detectada lo permite, lo dice.
 */
export function AccountGate({ choice, what, children }: Props) {
  if (choice.error) return <ErrorNote message={choice.error} todo="mira el diagnóstico en Este equipo y vuelve a intentarlo." />;
  if (choice.loading) {
    return <div className="flex flex-col gap-3" role="status" aria-label="Cargando…"><Skeleton className="h-24" /><Skeleton className="h-40" /></div>;
  }
  if (!choice.value) {
    return (
      <EmptyState icon={<Ban />} title={`Ninguna herramienta de este equipo permite ${what}.`}>
        Mira en Este equipo qué herramientas encontró copysse.
      </EmptyState>
    );
  }
  return <>{children}</>;
}
