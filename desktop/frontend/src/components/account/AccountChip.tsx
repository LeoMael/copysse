import type { Tool } from "../../bridge/types";
import { saysMain, type AccountOption } from "../../lib/accountChoice";
import { cn } from "../../lib/cn";
import { toolName } from "../../lib/tools";
import { ToolIcon } from "../tool/ToolIcon";
import { AccountName } from "./AccountName";

type Shown = Pick<AccountOption, "label" | "account">;

/** Una opción de cuenta: su comando y su correo (AccountName), y «principal» si lo es. Sin cuenta del backend, su texto. */
export function OptionName({ option: o }: { option: Shown }) {
  if (!o.account) return <span className="truncate">{o.label}</span>;
  return (
    <span className="flex min-w-0 items-baseline gap-1.5">
      <AccountName account={o.account} />
      {saysMain(o.account) && <>{" "}<span className="shrink-0 text-xs text-muted-foreground">(principal)</span></>}
    </span>
  );
}

interface Props {
  option: Shown;
  tool: Pick<Tool, "id" | "name">;
  /** Añade «· Claude Code» (cuando hay cuentas de varias herramientas). */
  showTool?: boolean;
  className?: string;
}

/** Una cuenta en una línea: el icono de su herramienta y su nombre. La usan el selector y los resúmenes. */
export function AccountChip({ option, tool, showTool = false, className }: Props) {
  return (
    <span className={cn("flex min-w-0 items-center gap-2", className)}>
      <ToolIcon tool={tool.id} name={tool.name} size="sm" />
      <OptionName option={option} />
      {showTool && <span className="shrink-0 text-muted-foreground">· {toolName(tool.id, tool.name)}</span>}
    </span>
  );
}
