import type { ReactNode } from "react";

/** Cabecera de una pantalla: título, explicación en una línea y acciones a la derecha. */
export function PageHeader({ title, description, actions }: { title: string; description?: ReactNode; actions?: ReactNode }) {
  return (
    <header className="mb-6 flex flex-wrap items-end justify-between gap-4">
      <div className="flex min-w-0 flex-col gap-1">
        <h1 className="text-[22px] font-semibold leading-8 tracking-[-0.02em]">{title}</h1>
        {description && <p className="max-w-2xl text-sm text-muted-foreground">{description}</p>}
      </div>
      {actions && <div className="flex items-center gap-2">{actions}</div>}
    </header>
  );
}

/** Contenedor de una pantalla: ancho cómodo de lectura, centrado. */
export function Page({ children, wide }: { children: ReactNode; wide?: boolean }) {
  return <div className={wide ? "mx-auto w-full max-w-[1080px] px-8 py-8" : "mx-auto w-full max-w-[760px] px-8 py-8"}>{children}</div>;
}
