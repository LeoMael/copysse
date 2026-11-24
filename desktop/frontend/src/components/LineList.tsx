import type { Line } from "../bridge/types";
import { cn } from "../lib/cn";
import { LineView } from "./lines/LineView";

/** Líneas del puente (texto ya saneado), cada una con el icono de su nivel. Sin líneas, nada. */
export function LineList({ lines, label, className }: { lines: Line[]; label?: string; className?: string }) {
  if (lines.length === 0) return null;
  return (
    <ul className={cn("flex flex-col gap-2", className)} aria-label={label}>
      {lines.map((line, i) => <LineView key={i} line={line} />)}
    </ul>
  );
}
