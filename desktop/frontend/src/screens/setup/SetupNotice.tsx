import { Wrench } from "lucide-react";
import type { SetupItem } from "../../bridge/setupTypes";
import { OpDialog } from "../../components/op/OpDialog";
import { Button } from "../../components/ui/button";
import { useSetupPlan } from "../../hooks/queries";
import { useOperation } from "../../hooks/useOperation";

/** El equipo está listo: no falta nada, ni siquiera algo bloqueado (todo needed = false). */
export function setupReady(items: SetupItem[]): boolean {
  return items.every((s) => !s.needed);
}

/** Lo que falta preparar en este equipo y se puede hacer desde aquí (needed y no blocked). */
export function pendingSetup(items: SetupItem[]): SetupItem[] {
  return items.filter((s) => s.needed && !s.blocked);
}

function adminText(items: SetupItem[]): string {
  return items.some((s) => s.needsAdmin)
    ? "Algo de esto necesita permisos de administrador: se piden una sola vez."
    : "Nada de esto necesita permisos de administrador.";
}

/** Aviso compacto: hace falta preparar el equipo; un botón lo hace en el acto (una confirmación). */
export function SetupNotice() {
  const plan = useSetupPlan();
  const op = useOperation();
  const pending = pendingSetup(plan.data ?? []);
  if (pending.length === 0 && op.state.phase === "idle") return null;
  const busy = op.state.phase !== "idle";
  return (
    <section className="flex items-start gap-3 rounded-lg border border-warning/30 bg-warning-soft px-4 py-3 text-sm" aria-label="Preparar este equipo">
      <Wrench className="mt-0.5 size-4 shrink-0 text-warning" aria-hidden="true" />
      <div className="flex min-w-0 flex-1 flex-col gap-0.5">
        <p className="font-medium">Antes, este equipo necesita prepararse</p>
        <p className="text-[13px] text-muted-foreground">{pending.map((s) => s.title).join(" · ")}. {adminText(pending)}</p>
      </div>
      {pending.length > 0 && (
        <Button size="sm" disabled={busy} onClick={() => void op.run((b) => b.StartSetup(pending.map((s) => s.id)))}>Preparar ahora</Button>
      )}
      <OpDialog title="Preparar este equipo" op={op} />
    </section>
  );
}
