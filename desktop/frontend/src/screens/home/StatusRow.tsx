import { ChevronRight, type LucideIcon } from "lucide-react";
import type { ReactNode } from "react";
import { StatusDot } from "../../components/ui/status-dot";
import type { Status } from "../../lib/status";

interface Props {
  icon: LucideIcon;
  title: string;
  desc: ReactNode;
  /** Estado a la derecha; undefined mientras se comprueba. */
  status: Status | undefined;
  onClick: () => void;
}

/** Una fila de «Este equipo» en Inicio: qué es, su resumen y su estado. Todo el texto es el nombre del botón. */
export function StatusRow({ icon: Icon, title, desc, status, onClick }: Props) {
  return (
    <button type="button" onClick={onClick}
      className="group flex w-full items-center gap-3.5 px-4 py-3.5 text-left transition-colors focus-visible:-outline-offset-2 hover:bg-surface-muted/70">
      <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-surface-muted text-muted-foreground ring-1 ring-inset ring-border [&_svg]:size-4.5">
        <Icon aria-hidden="true" />
      </span>
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="text-sm font-semibold leading-5">{title}</span>
        <span className="text-[13px] leading-5 text-muted-foreground">{desc}</span>
      </span>
      <span className="flex shrink-0 items-center gap-2 text-[13px] font-medium">
        {status ? <><StatusDot tone={status.tone} />{status.label}</> : <span className="text-muted-foreground">Comprobando…</span>}
      </span>
      <ChevronRight className="size-4 shrink-0 text-muted-foreground/60 transition-transform group-hover:translate-x-0.5 group-hover:text-foreground" aria-hidden="true" />
    </button>
  );
}
