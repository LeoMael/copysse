import type { ReactNode } from "react";
import { cn } from "../lib/cn";

interface Props {
  title: string;
  icon?: ReactNode;
  children?: ReactNode;
  action?: ReactNode;
  /** Sin borde ni fondo: dentro de una tarjeta que ya los tiene. */
  bare?: boolean;
}

/** Estado vacío con icono, explicación y, si tiene sentido, una acción. */
export function EmptyState({ title, icon, children, action, bare }: Props) {
  return (
    <div className={cn("flex flex-col items-center gap-2 px-6 text-center", bare ? "py-8" : "rounded-lg border border-dashed border-input bg-surface/60 py-10")}>
      {icon && <div className="mb-1 flex size-10 items-center justify-center rounded-full bg-surface-muted text-muted-foreground [&_svg]:size-5">{icon}</div>}
      <p className="text-sm font-medium">{title}</p>
      {children && <div className="max-w-md text-[0.8125rem] text-muted-foreground">{children}</div>}
      {action && <div className="mt-2 flex gap-2">{action}</div>}
    </div>
  );
}
