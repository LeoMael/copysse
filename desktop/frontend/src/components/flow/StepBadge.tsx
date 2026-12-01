import { Check } from "lucide-react";
import { cn } from "../../lib/cn";

export type StepStatus = "pending" | "active" | "done";

/** Cómo se dice el estado de un paso a un lector de pantalla (el círculo es solo visual). */
export const STEP_STATUS_LABEL: Record<StepStatus, string> = {
  pending: "pendiente",
  active: "en curso",
  done: "hecho",
};

const STYLE: Record<StepStatus, string> = {
  pending: "border border-input bg-surface text-muted-foreground",
  active: "bg-primary text-primary-foreground shadow-xs",
  done: "bg-success-soft text-success ring-1 ring-inset ring-success/30",
};

/** El círculo numerado de un paso: número (pendiente o en curso) o una marca (hecho). Decorativo. */
export function StepBadge({ n, status, small = false }: { n: number; status: StepStatus; small?: boolean }) {
  return (
    <span aria-hidden="true" data-step-status={status}
      className={cn("flex shrink-0 items-center justify-center rounded-full font-semibold tabular-nums",
        small ? "size-5 text-[0.6875rem]" : "size-7 text-[0.8125rem]", STYLE[status])}>
      {status === "done" ? <Check className={small ? "size-3" : "size-3.5"} strokeWidth={3} /> : n}
    </span>
  );
}
