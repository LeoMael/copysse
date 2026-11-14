import { ChevronRight, type LucideIcon } from "lucide-react";
import { cn } from "../../lib/cn";

interface Props {
  icon: LucideIcon;
  title: string;
  desc: string;
  disabled?: boolean;
  compact?: boolean;
  onClick: () => void;
}

/** Tarjeta de una tarea de Inicio: todo el texto forma parte del nombre del botón. */
export function TaskCard({ icon: Icon, title, desc, disabled, compact, onClick }: Props) {
  return (
    <button type="button" disabled={disabled} onClick={onClick}
      className={cn(
        "group flex w-full items-center gap-3.5 rounded-lg border border-border bg-surface text-left shadow-xs transition-[border-color,box-shadow,background-color]",
        "hover:border-input hover:shadow-sm disabled:cursor-not-allowed disabled:opacity-55 disabled:shadow-none",
        compact ? "px-3.5 py-3" : "px-4 py-4",
      )}>
      <span className={cn("flex shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary-soft-foreground",
        compact ? "size-8 [&_svg]:size-4" : "size-10 [&_svg]:size-5")}>
        <Icon aria-hidden="true" />
      </span>
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="text-sm font-semibold leading-5">{title}</span>
        <span className="truncate text-[13px] leading-5 text-muted-foreground">{desc}</span>
      </span>
      <ChevronRight className="size-4 shrink-0 text-muted-foreground/60 transition-transform group-hover:translate-x-0.5 group-hover:text-foreground group-disabled:hidden" aria-hidden="true" />
    </button>
  );
}
