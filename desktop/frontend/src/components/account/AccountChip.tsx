import type { Tool } from "../../bridge/types";
import { cn } from "../../lib/cn";
import { toolName } from "../../lib/tools";
import { ToolIcon } from "../tool/ToolIcon";

interface Props {
  /** Cómo se llama la cuenta (correo o comando, con «(principal)» si lo es). */
  label: string;
  tool: Pick<Tool, "id" | "name">;
  /** Añade «· Claude Code» (cuando hay cuentas de varias herramientas). */
  showTool?: boolean;
  className?: string;
}

/** Una cuenta en una línea: el icono de su herramienta y su nombre. La usan el selector y los resúmenes. */
export function AccountChip({ label, tool, showTool = false, className }: Props) {
  return (
    <span className={cn("flex min-w-0 items-center gap-2", className)}>
      <ToolIcon tool={tool.id} name={tool.name} size="sm" />
      <span className="truncate">{label}</span>
      {showTool && <span className="shrink-0 text-muted-foreground">· {toolName(tool.id, tool.name)}</span>}
    </span>
  );
}
