import type { ReactNode } from "react";
import { CopyButton } from "./CopyButton";

/** Un comando (o un enlace) entero, para copiar: nunca se recorta (el final suele ser lo importante). */
export function CommandBox({ command, label = "Comando", extra }: { command: string; label?: string; extra?: ReactNode }) {
  return (
    <div className="flex items-start gap-2 rounded-md border border-border bg-surface-muted py-1.5 pl-3 pr-1.5" role="group" aria-label={label}>
      <code className="min-w-0 flex-1 select-all break-all py-1 text-[0.78125rem] leading-5">{command}</code>
      <div className="flex shrink-0 items-center gap-1.5">
        {extra}
        <CopyButton text={command} />
      </div>
    </div>
  );
}
