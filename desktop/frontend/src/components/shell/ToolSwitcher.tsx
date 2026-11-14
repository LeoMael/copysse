import { Select as S } from "radix-ui";
import type { Tool } from "../../bridge/types";
import { cn } from "../../lib/cn";
import { ExperimentalBadge } from "../ExperimentalBadge";
import { SelectContent, SelectItem, SelectTrigger, SelectValue } from "../ui/select";
import { Skeleton } from "../ui/skeleton";

/** Inicial de la herramienta como icono (no hay logotipos: nada de marcas). */
function ToolGlyph({ tool, className }: { tool: Tool; className?: string }) {
  return (
    <span aria-hidden="true" className={cn("flex size-5 items-center justify-center rounded-[5px] bg-primary-soft text-[11px] font-semibold text-primary-soft-foreground", className)}>
      {(tool.name || tool.id).slice(0, 1).toUpperCase()}
    </span>
  );
}

interface Props {
  tools: Tool[] | undefined;
  current: Tool | undefined;
  onTool: (id: string) => void;
}

/** Selector de herramienta de la barra superior: todas las pantallas trabajan con la elegida. */
export function ToolSwitcher({ tools, current, onTool }: Props) {
  if (!tools) return <Skeleton className="h-8 w-48" />;
  return (
    <div className="flex items-center gap-2">
      {current?.experimental && <ExperimentalBadge />}
      <S.Root value={current?.id ?? ""} onValueChange={onTool}>
        <SelectTrigger aria-label="Herramienta" className="h-8 w-auto min-w-48 justify-start gap-2 border-border bg-surface pl-1.5 font-medium [&>svg:last-child]:ml-auto">
          {current && <ToolGlyph tool={current} />}
          <SelectValue placeholder="Elige una herramienta" />
        </SelectTrigger>
        <SelectContent align="end">
          {tools.map((t) => (
            <SelectItem key={t.id} value={t.id} disabled={!t.detected} hint={t.detected ? t.version : "no detectada"}>
              {t.name || t.id}{t.experimental ? " · experimental" : ""}
            </SelectItem>
          ))}
        </SelectContent>
      </S.Root>
    </div>
  );
}
