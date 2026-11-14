import { CircleAlert, CircleCheck, Info, TriangleAlert } from "lucide-react";
import type { ComponentProps, ReactNode } from "react";
import { cn } from "../lib/cn";

type Tone = "info" | "ok" | "warn" | "danger";

const STYLE: Record<Tone, { box: string; icon: ReactNode }> = {
  info: { box: "border-border bg-surface-muted/70", icon: <Info className="size-4 text-primary" aria-hidden="true" /> },
  ok: { box: "border-success/25 bg-success-soft", icon: <CircleCheck className="size-4 text-success" aria-hidden="true" /> },
  warn: { box: "border-warning/30 bg-warning-soft", icon: <TriangleAlert className="size-4 text-warning" aria-hidden="true" /> },
  danger: { box: "border-danger/25 bg-danger-soft", icon: <CircleAlert className="size-4 text-danger" aria-hidden="true" /> },
};

interface Props extends Omit<ComponentProps<"div">, "title"> {
  tone?: Tone;
  title?: ReactNode;
  /** Sin icono (p. ej., cuando el contenido ya lleva los suyos). */
  plain?: boolean;
}

/** Aviso en línea: icono, título opcional y explicación. */
export function Callout({ tone = "info", title, plain, className, children, ...props }: Props) {
  const s = STYLE[tone];
  return (
    <div className={cn("flex gap-3 rounded-lg border px-4 py-3 text-sm leading-5", s.box, className)} {...props}>
      {!plain && <span className="mt-0.5 shrink-0">{s.icon}</span>}
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        {title && <p className="font-medium">{title}</p>}
        {children}
      </div>
    </div>
  );
}
