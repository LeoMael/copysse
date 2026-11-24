import type { ComponentProps, ReactNode } from "react";
import type { LineKind } from "../bridge/types";
import { cn } from "../lib/cn";
import { LevelIcon } from "./lines/LevelIcon";

type Tone = "info" | "ok" | "warn" | "danger";

const STYLE: Record<Tone, { box: string; kind: LineKind }> = {
  info: { box: "border-border bg-surface-muted/70", kind: "info" },
  ok: { box: "border-success/25 bg-success-soft", kind: "ok" },
  warn: { box: "border-warning/30 bg-warning-soft", kind: "warn" },
  danger: { box: "border-danger/25 bg-danger-soft", kind: "error" },
};

interface Props extends Omit<ComponentProps<"div">, "title"> {
  tone?: Tone;
  title?: ReactNode;
  /** Sin icono (p. ej., cuando el contenido ya lleva los suyos). */
  plain?: boolean;
}

/** Aviso en línea: icono (el del nivel, como en las líneas del backend), título opcional y explicación. */
export function Callout({ tone = "info", title, plain, className, children, ...props }: Props) {
  const s = STYLE[tone];
  return (
    <div className={cn("flex gap-3 rounded-lg border px-4 py-3 text-sm leading-5", s.box, className)} {...props}>
      {!plain && <LevelIcon kind={s.kind} decorative className={cn("mt-0.5", tone === "info" && "text-primary")} />}
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        {title && <p className="font-medium">{title}</p>}
        {children}
      </div>
    </div>
  );
}
