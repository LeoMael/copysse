import { Ban } from "lucide-react";
import type { ReactNode } from "react";
import type { Caps } from "../bridge/types";
import { usable, type ToolAccount } from "../hooks/useToolAccount";
import { EmptyState } from "./EmptyState";
import { ErrorNote } from "./ErrorNote";
import { Button } from "./ui/button";
import { Skeleton } from "./ui/skeleton";

interface Props {
  ta: ToolAccount;
  cap: keyof Caps;
  /** Qué no se puede hacer, en una frase ("llevar la cuenta a otro equipo"). */
  what: string;
  onTool: (id: string) => void;
  children: ReactNode;
}

/**
 * Enseña la pantalla solo si la herramienta de arriba tiene la capacidad; si no, lo dice y ofrece
 * cambiar a una que sí. Mientras se carga, un esqueleto (nunca bloquea).
 */
export function ToolGate({ ta, cap, what, onTool, children }: Props) {
  if (ta.toolsError) return <ErrorNote message={ta.toolsError} todo="revisa el Diagnóstico y vuelve a intentarlo." />;
  if (ta.loading || ta.accountsLoading) return <div className="flex flex-col gap-3" role="status" aria-label="Cargando…"><Skeleton className="h-24" /><Skeleton className="h-40" /></div>;
  if (ta.tool) return <>{children}</>;
  const others = ta.tools.filter((t) => usable(t, cap));
  const name = ta.selected?.name ?? "Esta herramienta";
  return (
    <EmptyState icon={<Ban />} title={`${name} no permite ${what}.`}
      action={others.map((t) => <Button key={t.id} onClick={() => onTool(t.id)}>Usar {t.name || t.id}</Button>)}>
      {others.length > 0 ? "Cambia de herramienta arriba o aquí mismo." : "Ninguna herramienta detectada en este equipo lo permite."}
    </EmptyState>
  );
}
