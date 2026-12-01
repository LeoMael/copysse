import { useState } from "react";
import { Callout } from "../../components/Callout";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { SectionHeader } from "../../components/shell/SectionHeader";
import { Skeleton } from "../../components/ui/skeleton";
import { useSetupPlan } from "../../hooks/queries";
import { useOperation } from "../../hooks/useOperation";
import { SetupList } from "./SetupList";
import { pendingSetup, setupReady } from "./setupPlan";
import { SetupReady } from "./SetupReady";

function OnlyBlocked() {
  return (
    <Callout tone="ok" role="status" title="Ya está hecho todo lo que se puede hacer desde aquí.">
      <p className="text-muted-foreground">Lo que queda necesita a quien administra este equipo: abajo tienes el porqué.</p>
    </Callout>
  );
}

/**
 * Preparar este equipo: todo lo necesario a la vista y elegido al principio, con una sola confirmación
 * (StartSetup). Lo bloqueado (p. ej., por una política de la empresa) se muestra aparte, con el porqué.
 */
export function SetupPanel({ onLater }: { onLater: () => void }) {
  const plan = useSetupPlan();
  const op = useOperation();
  // null = lo recomendado (lo que hace falta).
  const [picked, setPicked] = useState<string[] | null>(null);
  const items = plan.data ?? [];
  const usable = items.filter((s) => !s.blocked);
  const chosen = (picked ?? pendingSetup(items).map((s) => s.id)).filter((id) => usable.some((s) => s.id === id));
  const toggle = (id: string, on: boolean) => setPicked(on ? [...chosen, id] : chosen.filter((x) => x !== id));
  // Listo: no falta nada, ni lo bloqueado. Sin lista ni "Preparar": solo lo que ya está.
  const ready = plan.data !== undefined && setupReady(items) && op.state.phase === "idle";
  // Lo que se puede hacer desde aquí ya está hecho, pero queda algo bloqueado.
  const onlyBlocked = plan.data !== undefined && !ready && pendingSetup(items).length === 0;
  return (
    <section aria-label="Preparar este equipo" className="flex flex-col gap-4">
      <SectionHeader title="Preparar este equipo" description={ready ? undefined : "Lo necesario ya está marcado: pulsa Preparar y se confirma una sola vez."} />
      <div className="flex flex-col gap-4">
        <ErrorNote message={plan.error} todo="vuelve a abrir esta pantalla; si sigue, mira el diagnóstico." />
        {plan.loading && <Skeleton className="h-64" role="status" aria-label="Cargando…" />}
        {ready && <SetupReady items={items} />}
        {onlyBlocked && <OnlyBlocked />}
        {plan.data && !ready && (
          <SetupList items={items} chosen={chosen} toggle={toggle} admin={usable.some((s) => s.needsAdmin && chosen.includes(s.id))}
            busy={op.state.phase !== "idle"} onPrepare={() => void op.run((b) => b.StartSetup(chosen))} onLater={onLater} />
        )}
      </div>
      <OpDialog title="Preparar este equipo" op={op} onClosed={() => setPicked(null)} />
    </section>
  );
}
