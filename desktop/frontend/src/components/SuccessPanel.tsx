import { CircleCheck } from "lucide-react";
import type { ReactNode } from "react";

interface Props {
  title: string;
  children?: ReactNode;
  /** Pasos siguientes, en orden. */
  next?: string[];
  nextTitle?: string;
  actions?: ReactNode;
}

/** Pantalla de éxito: qué se hizo y qué hacer después. */
export function SuccessPanel({ title, children, next = [], nextTitle = "Y ahora", actions }: Props) {
  return (
    <section className="flex flex-col gap-5 rounded-xl border border-border bg-surface p-6 shadow-xs" aria-label="Terminado">
      <div className="flex items-center gap-3">
        <span className="flex size-10 items-center justify-center rounded-full bg-success-soft text-success"><CircleCheck className="size-5" aria-hidden="true" /></span>
        <h2 className="text-lg font-semibold tracking-[-0.01em]">{title}</h2>
      </div>
      {children && <div className="flex flex-col gap-3">{children}</div>}
      {next.length > 0 && (
        <div className="flex flex-col gap-2.5">
          <h3 className="text-[13px] font-semibold uppercase tracking-wide text-muted-foreground">{nextTitle}</h3>
          <ol className="flex flex-col gap-2">
            {next.map((s, i) => (
              <li key={s} className="flex items-start gap-3 text-sm">
                <span className="flex size-5 shrink-0 items-center justify-center rounded-full bg-primary-soft text-[11px] font-semibold text-primary-soft-foreground">{i + 1}</span>
                <span>{s}</span>
              </li>
            ))}
          </ol>
        </div>
      )}
      {actions && <div className="flex flex-wrap gap-2 border-t border-border pt-4">{actions}</div>}
    </section>
  );
}
