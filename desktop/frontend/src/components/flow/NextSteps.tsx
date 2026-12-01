import type { ReactNode } from "react";

/** Pasos que hay que hacer después (o en el otro equipo), numerados y en orden. */
export function NextSteps({ title, steps }: { title: string; steps: ReactNode[] }) {
  if (steps.length === 0) return null;
  return (
    <section className="flex flex-col gap-2.5" aria-label={title}>
      <h3 className="text-[0.8125rem] font-semibold text-foreground">{title}</h3>
      <ol className="flex flex-col gap-2.5">
        {steps.map((s, i) => (
          <li key={i} className="flex items-start gap-3 text-sm leading-5">
            <span aria-hidden="true" className="flex size-5 shrink-0 items-center justify-center rounded-full bg-primary-soft text-[0.6875rem] font-semibold text-primary-soft-foreground">{i + 1}</span>
            <span className="min-w-0">{s}</span>
          </li>
        ))}
      </ol>
    </section>
  );
}
