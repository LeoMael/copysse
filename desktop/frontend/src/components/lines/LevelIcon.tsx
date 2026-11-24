import { CircleAlert, CircleCheck, Info, OctagonAlert, TriangleAlert, type LucideIcon } from "lucide-react";
import type { LineKind } from "../../bridge/types";
import { cn } from "../../lib/cn";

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

interface Props {
  kind: LineKind;
  className?: string;
  /** Solo adorno (el texto de al lado ya dice el nivel): sin nombre para el lector de pantalla. */
  decorative?: boolean;
}

/**
 * Icono y color de un nivel, los mismos en las líneas del backend, los avisos (Callout) y los toasts. Su
 * nombre va en aria-label, salvo si es decorativo.
 */
export function LevelIcon({ kind, className, decorative = false }: Props) {
  const Icon = ICONS[kind] ?? Info;
  const a11y = decorative ? { "aria-hidden": true } : { role: "img", "aria-label": LEVEL_LABEL[kind] ?? kind };
  return <Icon className={cn("size-4 shrink-0", COLOR[kind], className)} {...a11y} />;
}
