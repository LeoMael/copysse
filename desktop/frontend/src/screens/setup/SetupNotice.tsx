import { TerminalSquare, Wrench } from "lucide-react";
import type { SetupItem } from "../../bridge/setupTypes";
import { OpDialog } from "../../components/op/OpDialog";
import { Button } from "../../components/ui/button";
import { useSetupPlan } from "../../hooks/queries";
import { useOperation } from "../../hooks/useOperation";
import { cn } from "../../lib/cn";
import { pendingSetup } from "./setupPlan";

function adminText(items: SetupItem[]): string {
  return items.some((s) => s.needsAdmin)
    ? "Algo de esto necesita permisos de administrador: se piden una sola vez."
    : "Un clic, sin permisos de administrador.";
}

const TONE = {
  /** Hace falta antes de seguir (p. ej., al añadir cuentas). */
  warn: { box: "border-warning/30 bg-warning-soft", icon: Wrench, iconCls: "text-warning" },
  /** Conviene, después de algo (p. ej., al traer una cuenta: su comando en cualquier terminal). */
  info: { box: "border-border bg-surface-muted/50", icon: TerminalSquare, iconCls: "text-primary" },
} as const;

interface Props {
  tone?: keyof typeof TONE;
  /** Nombre de la región. */
  label?: string;
  title?: string;
}

/**
 * Aviso compacto: falta preparar el equipo (lo que se puede hacer desde aquí) y un botón que lo hace en el
 * acto, con una confirmación. Si no falta nada, no dice nada.
 */
export function SetupNotice({ tone = "warn", label = "Preparar este equipo", title = "Antes, este equipo necesita prepararse" }: Props) {
  const plan = useSetupPlan();
  const op = useOperation();
  const pending = pendingSetup(plan.data ?? []);
  if (pending.length === 0 && op.state.phase === "idle") return null;
  const { box, icon: Icon, iconCls } = TONE[tone];
  return (
    <section className={cn("flex items-start gap-3 rounded-lg border px-4 py-3 text-sm", box)} aria-label={label}>
      <Icon className={cn("mt-0.5 size-4 shrink-0", iconCls)} aria-hidden="true" />
      <div className="flex min-w-0 flex-1 flex-col gap-0.5">
        <p className="font-medium">{title}</p>
        {pending.length > 0 && <p className="text-[0.8125rem] text-muted-foreground">Falta: {pending.map((s) => s.title).join(" · ")}. {adminText(pending)}</p>}
      </div>
      {pending.length > 0 && (
        <Button size="sm" disabled={op.state.phase !== "idle"} onClick={() => void op.run((b) => b.StartSetup(pending.map((s) => s.id)))}>Preparar ahora</Button>
      )}
      <OpDialog title="Preparar este equipo" op={op} />
    </section>
  );
}
