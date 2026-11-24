import { ChevronRight, type LucideIcon } from "lucide-react";

interface Props {
  icon: LucideIcon;
  title: string;
  desc: string;
  disabled?: boolean;
  onClick: () => void;
}

/**
 * Tarjeta de una tarea de Inicio: todo el texto forma parte del nombre del botón. En una rejilla estrecha
 * (ventana pequeña) se compacta para que el título quepa en una línea.
 */
export function TaskCard({ icon: Icon, title, desc, disabled, onClick }: Props) {
  return (
    <button type="button" disabled={disabled} onClick={onClick}
      className="group flex h-full w-full items-center gap-3.5 rounded-lg border border-border bg-surface px-4 py-4 text-left shadow-xs transition-[border-color,box-shadow,background-color] hover:border-input hover:shadow-sm disabled:cursor-not-allowed disabled:opacity-55 disabled:shadow-none @max-3xl:gap-3 @max-3xl:px-3.5">
      <span className="flex size-10 @max-3xl:size-9 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary-soft-foreground [&_svg]:size-5">
        <Icon aria-hidden="true" />
      </span>
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="text-sm font-semibold leading-5">{title}</span>
        <span className="text-[13px] leading-5 text-muted-foreground">{desc}</span>
      </span>
      <ChevronRight className="size-4 shrink-0 text-muted-foreground/60 transition-transform group-hover:translate-x-0.5 group-hover:text-foreground group-disabled:hidden @max-3xl:hidden" aria-hidden="true" />
    </button>
  );
}
