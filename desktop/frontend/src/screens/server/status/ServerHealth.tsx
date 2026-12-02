import type { Server } from "../../../bridge/serverTypes";
import type { Check } from "../../../bridge/types";
import { ErrorNote } from "../../../components/ErrorNote";
import { Skeleton } from "../../../components/ui/skeleton";
import { isProblem } from "../../../lib/checks";
import { CheckSection } from "../../doctor/CheckSection";
import { DoctorSummary } from "../../doctor/DoctorSummary";
import { OkGroups } from "../../doctor/OkGroups";

interface Props {
  server: Server;
  /** undefined mientras no se sabe. */
  checks: Check[] | undefined;
  error: string | undefined;
  loading: boolean;
  /** El único arreglo seguro (los permisos del almacén) lo vuelve a revisar y lo confirma el backend. */
  onFix: () => void;
  busy: boolean;
}

/** El estado del servidor como Diagnóstico: resumen, lo que pide atención (con su arreglo) y lo correcto, plegado. */
export function ServerHealth({ server, checks, error, loading, onFix, busy }: Props) {
  const list = checks ?? [];
  return (
    <section aria-label="Estado del servidor" className="flex flex-col gap-4">
      <ErrorNote message={error}
        todo={`comprueba que el servidor está encendido y que «ssh ${server.target}» funciona en una terminal; después, «Volver a comprobar».`} />
      {loading && <div role="status" aria-label="Comprobando el servidor…" className="flex flex-col gap-3"><Skeleton className="h-[4.625rem]" /><Skeleton className="h-32" /></div>}
      {checks && <DoctorSummary checks={list} where="en tu servidor" />}
      <CheckSection title="Requiere atención" checks={list.filter(isProblem)} onFix={onFix} busy={busy} />
      {checks && <OkGroups checks={list} nameOf={() => server.name} />}
    </section>
  );
}
