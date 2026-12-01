import type { ComponentProps, ReactNode } from "react";
import { cn } from "../../lib/cn";

/** Grupo de botones pegados (filtros, vistas): uno activo cada vez. */
export function Segmented({ label, className, children }: { label: string; className?: string; children: ReactNode }) {
  return (
    <div role="group" aria-label={label}
      className={cn("inline-flex w-fit max-w-full flex-wrap items-center gap-0.5 rounded-lg bg-surface-muted p-0.5 ring-1 ring-inset ring-border", className)}>
      {children}
    </div>
  );
}

/** Un botón del grupo; `active` se anuncia con aria-pressed. */
export function Segment({ active, className, ...props }: Omit<ComponentProps<"button">, "type"> & { active: boolean }) {
  return (
    <button type="button" aria-pressed={active}
      className={cn(
        "inline-flex h-7 items-center gap-1.5 rounded-md px-2.5 text-[0.8125rem] font-medium transition-colors [&_svg]:size-3.5",
        active ? "bg-surface text-foreground shadow-xs ring-1 ring-border" : "text-muted-foreground hover:text-foreground",
        className,
      )} {...props} />
  );
}
