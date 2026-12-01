import { ArrowLeft } from "lucide-react";
import type { ReactNode } from "react";

interface Props {
  title: string;
  description?: ReactNode;
  actions?: ReactNode;
  /** Volver a la pantalla de la que cuelga esta (un asistente dentro de Servidor). */
  back?: { label: string; run: () => void };
}

/** Cabecera de una pantalla: título, explicación en una línea y acciones a la derecha (y volver, encima). */
export function PageHeader({ title, description, actions, back }: Props) {
  return (
    <header className="mb-6 shrink-0 flex flex-wrap items-end justify-between gap-4 max-sm:mb-5">
      <div className="flex min-w-0 flex-col gap-1">
        {back && (
          <button type="button" onClick={back.run}
            className="-ml-1 inline-flex w-fit items-center gap-1.5 rounded-md px-1 text-[0.8125rem] font-medium text-muted-foreground hover:text-foreground">
            <ArrowLeft className="size-3.5" aria-hidden="true" /> {back.label}
          </button>
        )}
        <h1 className="text-[1.375rem] font-semibold leading-8 tracking-[-0.02em]">{title}</h1>
        {description && <p className="max-w-[90ch] text-sm text-muted-foreground">{description}</p>}
      </div>
      {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
    </header>
  );
}
