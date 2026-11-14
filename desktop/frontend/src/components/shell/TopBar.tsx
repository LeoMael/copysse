import type { Tool } from "../../bridge/types";
import type { ScreenId } from "../../screens/types";
import { NAV_ITEMS } from "./nav";
import { ToolSwitcher } from "./ToolSwitcher";

interface Props {
  screen: ScreenId;
  tools: Tool[] | undefined;
  current: Tool | undefined;
  onTool: (id: string) => void;
}

/** Barra superior: dónde estás y con qué herramienta trabajas. */
export function TopBar({ screen, tools, current, onTool }: Props) {
  const item = NAV_ITEMS.find((n) => n.id === screen);
  const Icon = item?.icon;
  return (
    <header className="flex h-13 shrink-0 items-center justify-between gap-4 border-b border-border bg-surface/80 px-6 backdrop-blur" aria-label="Barra superior">
      <p className="flex items-center gap-2 text-[13px] font-medium text-muted-foreground">
        {Icon && <Icon className="size-4" aria-hidden="true" />}
        {item?.label}
      </p>
      <ToolSwitcher tools={tools} current={current} onTool={onTool} />
    </header>
  );
}
