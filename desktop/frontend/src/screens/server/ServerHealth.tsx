import type { Server } from "../../bridge/serverTypes";
import type { Check } from "../../bridge/types";
import { ErrorNote } from "../../components/ErrorNote";
import { Skeleton } from "../../components/ui/skeleton";
import type { Query } from "../../hooks/useQuery";
import { isProblem } from "../../lib/checks";
import { CheckSection } from "../doctor/CheckSection";
import { DoctorSummary } from "../doctor/DoctorSummary";
import { OkGroups } from "../doctor/OkGroups";

interface Props {
  server: Server;
  checks: Query<Check[]>;
  /** El único arreglo seguro (los permisos del almacén) lo vuelve a revisar y lo confirma el backend. */
  onFix: () => void;
  busy: boolean;
}

/** El estado del servidor como Diagnóstico: resumen, lo que pide atención (con su arreglo) y lo correcto, plegado. */
export function ServerHealth({ server, checks, onFix, busy }: Props) {
  const list = checks.data ?? [];
  return (
    <section aria-label="Estado del servidor" className="flex flex-col gap-4">
      <h2 className="text-[13px] font-semibold text-muted-foreground">Estado</h2>
      <ErrorNote message={checks.error}
        todo={`comprueba que el servidor está encendido y que «ssh ${server.target}» funciona en una terminal; después, «Volver a comprobar».`} />
      {checks.loading && <div role="status" aria-label="Comprobando el servidor…" className="flex flex-col gap-3"><Skeleton className="h-[74px]" /><Skeleton className="h-32" /></div>}
      {checks.data && <DoctorSummary checks={list} where="en tu servidor" />}
      <CheckSection title="Requiere atención" checks={list.filter(isProblem)} onFix={onFix} busy={busy} />
      {checks.data && <OkGroups checks={list} nameOf={() => server.name} />}
    </section>
  );
}
