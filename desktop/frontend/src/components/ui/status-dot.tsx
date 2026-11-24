import { cn } from "../../lib/cn";
import type { StatusTone } from "../../lib/status";

const TONE: Record<StatusTone, string> = {
  ok: "bg-success",
  warn: "bg-warning",
  danger: "bg-danger",
  muted: "bg-muted-foreground/45",
};

/** Punto de color de un estado. Decorativo: el estado va siempre en texto al lado. */
export function StatusDot({ tone, className }: { tone: StatusTone; className?: string }) {
  return <span aria-hidden="true" className={cn("inline-block size-2 shrink-0 rounded-full", TONE[tone], className)} />;
}
