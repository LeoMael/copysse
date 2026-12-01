import type { Line } from "../../bridge/types";
import { LineList } from "../LineList";

/** El plan que manda el backend antes de preguntar (op:review): qué va a pasar, en llano. */
export function PlanSection({ lines }: { lines: Line[] }) {
  if (lines.length === 0) return null;
  return (
    <section aria-label="Lo que va a pasar" className="flex flex-col gap-2.5 rounded-lg border border-border bg-surface-muted/50 px-4 py-3">
      <h3 className="text-[0.8125rem] font-semibold text-muted-foreground">Lo que va a pasar</h3>
      <LineList lines={lines} />
    </section>
  );
}
