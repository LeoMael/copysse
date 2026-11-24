import type { Tool } from "../../bridge/types";
import { cn } from "../../lib/cn";
import { toolName } from "../../lib/tools";
import { ExperimentalBadge } from "../ExperimentalBadge";
import { ToolIcon, type ToolIconSize } from "./ToolIcon";

interface Props {
  tool: Pick<Tool, "id" | "name" | "experimental">;
  size?: ToolIconSize;
  className?: string;
  /** Clases del nombre (p. ej., para hacerlo título). */
  nameClassName?: string;
}

/** Icono + nombre visible de la herramienta y, si lo es, la insignia «experimental» junto al nombre. */
export function ToolLabel({ tool, size = "sm", className, nameClassName }: Props) {
  return (
    <span className={cn("inline-flex min-w-0 items-center gap-2", className)}>
      <ToolIcon tool={tool.id} name={tool.name} size={size} />
      <span className={cn("truncate", nameClassName)}>{toolName(tool.id, tool.name)}</span>
      {tool.experimental && <ExperimentalBadge />}
    </span>
  );
}
