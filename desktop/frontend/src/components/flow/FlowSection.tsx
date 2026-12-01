import { useId, type ReactNode } from "react";
import { cn } from "../../lib/cn";
import { Button } from "../ui/button";
import { STEP_STATUS_LABEL, StepBadge, type StepStatus } from "./StepBadge";

interface Props {
  /** Número visible del apartado (1, 2…). */
  n: number;
  title: string;
  status: StepStatus;
  /** Qué se decide aquí, en una línea (con el apartado abierto). */
  description?: ReactNode;
  /** Lo elegido, en pocas palabras: se ve con el apartado plegado. */
  summary?: ReactNode;
  /** Plegable: `open` + `onToggle` («Cambiar» / «Hecho»). Sin `onToggle`, siempre abierto. */
  open?: boolean;
  onToggle?: () => void;
  children?: ReactNode;
}

/**
 * Un apartado numerado de un formulario: el usuario ve dónde está (número o ✓), qué se decide y, si ya
 * hay un valor por defecto, el resumen con «Cambiar». Un apartado pendiente solo enseña su título: dice
 * qué falta sin pedir nada todavía.
 */
export function FlowSection({ n, title, status, description, summary, open = true, onToggle, children }: Props) {
  const id = useId();
  const showBody = status !== "pending" && open;
  const action = open ? "Hecho" : "Cambiar";
  return (
    <section aria-labelledby={`${id}-t`} data-status={status}
      className={cn("rounded-lg border bg-surface shadow-xs transition-colors",
        status === "active" ? "border-primary/35" : "border-border", status === "pending" && "bg-surface/60 shadow-none")}>
      <div className="flex items-start gap-3 px-5 py-4 max-sm:px-4">
        <StepBadge n={n} status={status} />
        <div className="flex min-w-0 flex-1 flex-col gap-0.5 pt-0.5">
          <h2 id={`${id}-t`} className={cn("text-[15px] font-semibold leading-6 tracking-[-0.01em]", status === "pending" && "text-muted-foreground")}>
            {title}<span className="sr-only">, paso {n}, {STEP_STATUS_LABEL[status]}</span>
          </h2>
          {showBody && description && <p className="text-[13px] text-muted-foreground">{description}</p>}
          {!showBody && summary && <div className="min-w-0 text-[13px] text-muted-foreground">{summary}</div>}
        </div>
        {onToggle && status !== "pending" && (
          <Button size="sm" variant="ghost" className="-mr-2 text-primary-text" aria-expanded={open} aria-controls={`${id}-c`}
            aria-label={`${action} (${title})`} onClick={onToggle}>
            {action}
          </Button>
        )}
      </div>
      {showBody && children && <div id={`${id}-c`} className="flex flex-col gap-4 px-5 pb-5 pl-[60px] max-sm:px-4 max-sm:pl-4">{children}</div>}
    </section>
  );
}
