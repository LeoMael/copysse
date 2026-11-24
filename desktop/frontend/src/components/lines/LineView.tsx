import type { Line } from "../../bridge/types";
import { cn } from "../../lib/cn";
import { LevelIcon } from "./LevelIcon";

/** Pinta una línea del puente. El texto va SIEMPRE como texto (nunca HTML). */
export function LineView({ line }: { line: Line }) {
  return (
    <li className="flex items-start gap-2.5 text-sm leading-5">
      <LevelIcon kind={line.kind} className="mt-0.5" />
      <span className={cn("min-w-0 break-words", (line.kind === "danger" || line.kind === "error") && "font-medium")}>{line.text}</span>
    </li>
  );
}
