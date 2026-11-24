import { Fragment } from "react";
import { cn } from "../../lib/cn";
import { StepBadge } from "./StepBadge";

interface Props {
  /** El nombre de cada paso, en orden. */
  steps: string[];
  /** El paso actual (0 = el primero). */
  current: number;
}

/** «Paso 2 de 3» y la fila de pasos (hechos ✓, el actual resaltado, los que faltan en gris). */
export function StepIndicator({ steps, current }: Props) {
  return (
    <nav aria-label="Pasos" className="mb-4 flex flex-wrap items-center gap-x-4 gap-y-2">
      <p className="text-[13px] font-medium text-muted-foreground">Paso {current + 1} de {steps.length}</p>
      <ol className="flex min-w-0 flex-wrap items-center gap-2">
        {steps.map((label, i) => {
          const status = i < current ? "done" : i === current ? "active" : "pending";
          return (
            <Fragment key={label}>
              {i > 0 && <li aria-hidden="true" className={cn("h-px w-6 shrink-0", i <= current ? "bg-primary/40" : "bg-border")} />}
              <li aria-current={i === current ? "step" : undefined} className="flex items-center gap-2">
                <StepBadge n={i + 1} status={status} small />
                <span className={cn("text-[13px]", i === current ? "font-semibold text-foreground" : "text-muted-foreground")}>{label}</span>
              </li>
            </Fragment>
          );
        })}
      </ol>
    </nav>
  );
}
