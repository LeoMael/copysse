import type { ReactNode } from "react";

/** Estado vacío con explicación y, si tiene sentido, una acción. */
export function EmptyState({ title, children, action }: { title: string; children?: ReactNode; action?: ReactNode }) {
  return (
    <div className="empty-state">
      <p className="empty-title">{title}</p>
      {children && <p className="muted">{children}</p>}
      {action && <div className="actions actions-start">{action}</div>}
    </div>
  );
}
