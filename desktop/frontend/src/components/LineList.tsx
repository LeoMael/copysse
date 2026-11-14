import { CircleAlert, CircleCheck, Info, OctagonAlert, TriangleAlert, type LucideIcon } from "lucide-react";
import type { Line, LineKind } from "../bridge/types";

const ICONS: Record<LineKind, LucideIcon> = {
  info: Info,
  ok: CircleCheck,
  warn: TriangleAlert,
  danger: OctagonAlert,
  error: CircleAlert,
};

/** Nombre del nivel: solo para lectores de pantalla (aria-label del icono), nunca como texto visible. */
export const LEVEL_LABEL: Record<LineKind, string> = {
  info: "Información",
  ok: "Correcto",
  warn: "Aviso",
  danger: "Peligro",
  error: "Error",
};

export function LevelIcon({ kind, size = 16 }: { kind: LineKind; size?: number }) {
  const Icon = ICONS[kind] ?? Info;
  return <Icon className={`level-icon level-${kind}`} size={size} role="img" aria-label={LEVEL_LABEL[kind] ?? kind} />;
}

/** Pinta líneas del puente. El texto va SIEMPRE como texto (nunca HTML). */
export function LineView({ line }: { line: Line }) {
  return (
    <li className={`line line-${line.kind}`}>
      <LevelIcon kind={line.kind} />
      <span className="line-text">{line.text}</span>
    </li>
  );
}

export function LineList({ lines, label }: { lines: Line[]; label?: string }) {
  if (lines.length === 0) return null;
  return (
    <ul className="lines" aria-label={label}>
      {lines.map((line, i) => (
        <LineView key={i} line={line} />
      ))}
    </ul>
  );
}
