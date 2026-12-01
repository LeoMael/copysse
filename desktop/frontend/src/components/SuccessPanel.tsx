import { CircleCheck } from "lucide-react";
import { useEffect, useRef, type ReactNode } from "react";
import type { Line } from "../bridge/types";
import { NextSteps } from "./flow/NextSteps";
import { LineList } from "./LineList";
import { Disclosure } from "./ui/collapsible";

interface Props {
  title: string;
  /** Una línea bajo el título: qué se hizo, en llano. */
  description?: ReactNode;
  children?: ReactNode;
  /** Pasos siguientes, en orden (pueden llevar nombres de pantallas en negrita). */
  next?: ReactNode[];
  nextTitle?: string;
  actions?: ReactNode;
  /** Lo que dijo el backend, plegado al final («Detalles»). */
  details?: Line[];
  /** Nombre de la región (por omisión, «Terminado»). */
  label?: string;
}

/**
 * Pantalla de éxito (o de «ya está hecho»): qué se hizo, el siguiente paso concreto y las acciones. Al aparecer, el foco va al
 * título para que un lector de pantalla lo anuncie.
 */
export function SuccessPanel({ title, description, children, next = [], nextTitle = "Y ahora", actions, details = [], label = "Terminado" }: Props) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => heading.current?.focus(), []);
  return (
    <section data-wide="" className="overflow-hidden rounded-xl border border-border bg-surface shadow-sm" aria-label={label}>
      <div className="flex items-start gap-4 border-b border-success/20 bg-success-soft/50 px-6 py-5">
        <span className="flex size-10 shrink-0 items-center justify-center rounded-full bg-success-soft text-success ring-1 ring-inset ring-success/30">
          <CircleCheck className="size-5" aria-hidden="true" />
        </span>
        <div className="flex min-w-0 flex-col gap-0.5 pt-0.5">
          <h2 ref={heading} tabIndex={-1} className="text-lg font-semibold leading-7 tracking-[-0.01em] outline-none">{title}</h2>
          {description && <p className="text-[0.8125rem] text-muted-foreground">{description}</p>}
        </div>
      </div>
      <div className="@container"><div className="flex flex-col gap-x-10 gap-y-5 px-6 py-5 @min-[56rem]:flex-row">
        <div className="flex min-w-0 flex-1 flex-col gap-5 empty:hidden">{children}</div>
        <div className="flex min-w-0 flex-1 flex-col gap-5 empty:hidden">
          <NextSteps title={nextTitle} steps={next} />
          {details.length > 0 && <Disclosure label="Detalles"><LineList lines={details} /></Disclosure>}
        </div>
      </div></div>
      {actions && <div className="flex flex-wrap items-center gap-2 border-t border-border bg-surface-muted/40 px-6 py-3.5">{actions}</div>}
    </section>
  );
}
