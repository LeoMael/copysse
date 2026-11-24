import { CircleCheck, CircleSlash, CircleX, OctagonAlert, type LucideIcon } from "lucide-react";
import type { OpState } from "../../hooks/opState";
import { cn } from "../../lib/cn";

export type OpTone = "danger" | "done" | "canceled" | "failed";

/** Qué icono lleva el título del diálogo: peligro, terminado, cancelado o fallo; ninguno mientras trabaja. */
export function opTone(state: OpState): OpTone | null {
  if (state.question?.danger) return "danger";
  if (state.phase === "done") return "done";
  if (state.phase !== "error") return null;
  return state.canceled ? "canceled" : "failed";
}

const LOOK: Record<OpTone, { Icon: LucideIcon; cls: string }> = {
  danger: { Icon: OctagonAlert, cls: "bg-danger-soft text-danger ring-danger/25" },
  done: { Icon: CircleCheck, cls: "bg-success-soft text-success ring-success/25" },
  canceled: { Icon: CircleSlash, cls: "bg-surface-muted text-muted-foreground ring-border" },
  failed: { Icon: CircleX, cls: "bg-danger-soft text-danger ring-danger/25" },
};

/** Icono junto al título del diálogo (decorativo: el estado lo dicen el texto y los botones). */
export function OpStateIcon({ tone }: { tone: OpTone }) {
  const { Icon, cls } = LOOK[tone];
  return (
    <span className={cn("-mt-0.5 flex size-7 items-center justify-center rounded-full ring-1 ring-inset", cls)}>
      <Icon className="size-4" aria-hidden="true" />
    </span>
  );
}
