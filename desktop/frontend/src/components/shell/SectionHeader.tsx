import type { ReactNode } from "react";

interface Props {
  title: string;
  description?: ReactNode;
  /** Acciones o enlace a la derecha. */
  children?: ReactNode;
}

/** Título de un apartado dentro de una pantalla, con sus acciones a la derecha. */
export function SectionHeader({ title, description, children }: Props) {
  return (
    <div className="flex min-h-8 flex-wrap items-center justify-between gap-x-4 gap-y-2">
      <div className="flex min-w-0 flex-col">
        <h2 className="text-base font-semibold leading-6 tracking-[-0.01em]">{title}</h2>
        {description && <p className="text-[0.8125rem] text-muted-foreground">{description}</p>}
      </div>
      {children}
    </div>
  );
}
