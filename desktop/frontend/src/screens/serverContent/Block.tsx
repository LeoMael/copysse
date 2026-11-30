import type { ReactNode } from "react";

/** Uno de los dos bloques de En tu servidor, con su título y qué es. */
export function Block({ title, description, children }: { title: string; description: string; children: ReactNode }) {
  return (
    <section aria-label={title} className="@container flex flex-col gap-3">
      <div className="flex flex-col">
        <h2 className="text-base font-semibold leading-6 tracking-[-0.01em]">{title}</h2>
        <p className="text-[13px] text-muted-foreground">{description}</p>
      </div>
      {children}
    </section>
  );
}
