import { cn } from "../../lib/cn";
import { toolMeta } from "../../lib/tools";

export type ToolIconSize = "sm" | "md" | "lg";

const SIZE: Record<ToolIconSize, string> = {
  sm: "size-5 rounded-[5px] text-[0.59375rem]",
  md: "size-6 rounded-md text-[0.65625rem]",
  lg: "size-8 rounded-lg text-[0.78125rem]",
};

interface Props {
  /** Id de la herramienta ("claude", "codex", "agy"…). */
  tool: string;
  /** Nombre del backend, para el monograma de una herramienta desconocida. */
  name?: string;
  size?: ToolIconSize;
  className?: string;
}

/**
 * Icono de una herramienta: su monograma sobre su color (styles/tools.css). Es decorativo: el nombre va
 * siempre al lado, en texto.
 */
export function ToolIcon({ tool, name, size = "md", className }: Props) {
  const meta = toolMeta(tool, name);
  return (
    <span aria-hidden="true" data-tool-tone={meta.tone}
      className={cn("inline-flex shrink-0 select-none items-center justify-center bg-tool-soft font-semibold tracking-[0.02em] text-tool-fg",
        "ring-1 ring-inset ring-tool/30", SIZE[size], className)}>
      {meta.monogram}
    </span>
  );
}
