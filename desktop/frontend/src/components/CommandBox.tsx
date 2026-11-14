import type { ReactNode } from "react";
import { CopyButton } from "./CopyButton";

/** Un comando (o un enlace) para copiar, con su botón Copiar y acciones extra. */
export function CommandBox({ command, label = "Comando", extra }: { command: string; label?: string; extra?: ReactNode }) {
  return (
    <div className="flex items-center gap-2 rounded-md border border-border bg-surface-muted py-1.5 pl-3 pr-1.5" role="group" aria-label={label}>
      <code className="min-w-0 flex-1 truncate text-[13px]" title={command}>{command}</code>
      {extra}
      <CopyButton text={command} />
    </div>
  );
}
