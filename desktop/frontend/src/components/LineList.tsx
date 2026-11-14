import { CircleAlert, CircleCheck, Info, OctagonAlert, TriangleAlert, type LucideIcon } from "lucide-react";
import type { Line, LineKind } from "../bridge/types";
import { cn } from "../lib/cn";

const ICONS: Record<LineKind, LucideIcon> = {
  info: Info,
  ok: CircleCheck,
  warn: TriangleAlert,
  danger: OctagonAlert,
  error: CircleAlert,
};

const COLOR: Record<LineKind, string> = {
  info: "text-muted-foreground",
  ok: "text-success",
  warn: "text-warning",
  danger: "text-danger",
  error: "text-danger",
};

/** Nombre del nivel: solo para lectores de pantalla (aria-label del icono), nunca como texto visible. */
export const LEVEL_LABEL: Record<LineKind, string> = {
  info: "Información",
  ok: "Correcto",
  warn: "Aviso",
  danger: "Peligro",
  error: "Error",
};

export function LevelIcon({ kind, className }: { kind: LineKind; className?: string }) {
  const Icon = ICONS[kind] ?? Info;
  return <Icon className={cn("size-4 shrink-0", COLOR[kind], className)} role="img" aria-label={LEVEL_LABEL[kind] ?? kind} />;
}

/** Pinta una línea del puente. El texto va SIEMPRE como texto (nunca HTML). */
export function LineView({ line }: { line: Line }) {
  return (
    <li className="flex items-start gap-2.5 text-sm leading-5">
      <LevelIcon kind={line.kind} className="mt-0.5" />
      <span className={cn("min-w-0 break-words", (line.kind === "danger" || line.kind === "error") && "font-medium")}>{line.text}</span>
    </li>
  );
}

export function LineList({ lines, label, className }: { lines: Line[]; label?: string; className?: string }) {
  if (lines.length === 0) return null;
  return (
    <ul className={cn("flex flex-col gap-2", className)} aria-label={label}>
      {lines.map((line, i) => <LineView key={i} line={line} />)}
    </ul>
  );
}
