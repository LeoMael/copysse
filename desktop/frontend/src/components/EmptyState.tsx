import type { ReactNode } from "react";

/** Estado vacío con icono, explicación y, si tiene sentido, una acción. */
export function EmptyState({ title, icon, children, action }: { title: string; icon?: ReactNode; children?: ReactNode; action?: ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-2 rounded-lg border border-dashed border-input bg-surface/60 px-6 py-10 text-center">
      {icon && <div className="mb-1 flex size-10 items-center justify-center rounded-full bg-surface-muted text-muted-foreground [&_svg]:size-5">{icon}</div>}
      <p className="text-sm font-medium">{title}</p>
      {children && <div className="max-w-md text-[13px] text-muted-foreground">{children}</div>}
      {action && <div className="mt-2 flex gap-2">{action}</div>}
    </div>
  );
}
