import { useId } from "react";

/**
 * Isotipo de copysse, «C de capas», según el logo de la lámina de marca: cintas isométricas (bordes a 30°, 150° y en
 * vertical, esquinas redondeadas). Arriba una violeta en forma de tejado; abajo una C azul de dos capas: la de detrás,
 * doblada en forma de < (el pliegue es su cara de arriba, más oscura) y cuyo final asoma como una media luna sobre el
 * gancho, y la de delante, clara, que se enrosca en el gancho de la C. Rejilla de 100, la misma que
 * packaging/icon/copysse-mark.svg, copysse-mark-color.svg y el icono de la app (copysse.svg); si cambia uno, cambian todos.
 */
const SHAPES = {
  arriba: "M19.51 26.24L48.8 10.51A7.92 7.92 0 0 1 56.53 10.64L79.47 23.96A4.32 4.32 0 0 1 79.33 31.51L72.03 35.41A4.32 4.32 0 0 1 67.94 35.39L55.49 28.65A5.76 5.76 0 0 0 49.93 28.7L29.4 40.23A10.8 10.8 0 0 0 24.95 44.98L23.63 47.72A4.32 4.32 0 0 1 19.74 50.18L18.14 50.18A4.32 4.32 0 0 1 13.82 45.86L13.82 35.76A10.8 10.8 0 0 1 19.51 26.24Z",
  detras: "M15.49 56.45L42.98 41.18L40.1 46.58L32.9 58.82L29.69 62.03A1.8 1.8 0 0 0 30.22 64.94L51.45 74.61A8.28 8.28 0 0 1 56.3 82.15L56.3 85.28A4.85 4.85 0 0 1 49 89.47L18.1 71.4A8.64 8.64 0 0 1 13.82 63.94L13.82 59.29A3.24 3.24 0 0 1 15.49 56.45Z",
  pliegue: "M13.82 57.38L42.98 41.18L40.1 46.58L32.9 58.82L27.86 63.86L13.82 57.38Z",
  mediaLuna: "M40.1 42.76C42.98 40.28 46.22 38.3 50.18 38.16C53.06 38.08 55.22 38.52 57.38 39.31C54.86 39.16 52.34 38.88 49.82 39.24L42.98 43.34Z",
  delante: "M37.33 45.54L47 40.21A0.06 0.06 0 0 0 46.94 40.1L46.26 40.44A4.32 4.32 0 0 0 43.88 44L43.7 46.58A7.5 7.5 0 0 0 47.88 53.84L59.88 59.73A3.96 3.96 0 0 0 63.49 59.67L70.51 55.92A3.96 3.96 0 0 1 74.43 56.03L80.5 59.7A3.96 3.96 0 0 1 80.45 66.5L65.99 75A5.4 5.4 0 0 1 60.9 75.21L36.73 63.55A7.2 7.2 0 0 1 32.67 57.45L32.5 54.25A9.36 9.36 0 0 1 37.33 45.54Z",
} as const;

type ShapeName = keyof typeof SHAPES;

/** Degradados de marca de cada cinta (en la rejilla de 100): de dónde a dónde y de qué color a cuál. */
const GRADIENTS: Record<ShapeName, { from: string; to: string; line: readonly [string, string, string, string] }> = {
  arriba: { from: "#9466FF", to: "#7A49FB", line: ["14.9", "49.1", "85.1", "18.5"] },
  detras: { from: "#1C4CEE", to: "#3A9DFF", line: ["14.9", "63.5", "56.3", "85.1"] },
  pliegue: { from: "#1235D6", to: "#2152F1", line: ["13.82", "58.1", "41.9", "43.7"] },
  mediaLuna: { from: "#2556F2", to: "#121E66", line: ["40.1", "40.1", "57.02", "39.02"] },
  delante: { from: "#2B69F6", to: "#3DA4FF", line: ["32.9", "47.3", "85.1", "74.3"] },
};

/** Fondo azul noche del icono de la app (el mismo en claro y en oscuro). */
const TILE = { from: "#1A1846", to: "#0B0B24" };

/** Las cintas con los degradados de marca, el pliegue, la media luna y la sombra suave de la de delante sobre la de detrás. */
function ColoredGlyph({ id }: { id: string }) {
  const names = Object.keys(SHAPES) as ShapeName[];
  return (
    <>
      <defs>
        {names.map((n) => {
          const { from, to, line: [x1, y1, x2, y2] } = GRADIENTS[n];
          return (
            <linearGradient key={n} id={`${id}-${n}`} gradientUnits="userSpaceOnUse" x1={x1} y1={y1} x2={x2} y2={y2}>
              <stop offset="0" stopColor={from} />
              <stop offset="1" stopColor={to} />
            </linearGradient>
          );
        })}
        <clipPath id={`${id}-silueta-detras`}>
          <path d={SHAPES.detras} />
        </clipPath>
        <filter id={`${id}-difuminar`} x="-20%" y="-20%" width="140%" height="140%">
          <feGaussianBlur stdDeviation="1.4" />
        </filter>
      </defs>
      <path d={SHAPES.arriba} fill={`url(#${id}-arriba)`} />
      <path d={SHAPES.detras} fill={`url(#${id}-detras)`} />
      <path d={SHAPES.pliegue} fill={`url(#${id}-pliegue)`} clipPath={`url(#${id}-silueta-detras)`} />
      <path d={SHAPES.mediaLuna} fill={`url(#${id}-mediaLuna)`} />
      <g clipPath={`url(#${id}-silueta-detras)`}>
        <path d={SHAPES.delante} fill="#030A35" fillOpacity="0.55" filter={`url(#${id}-difuminar)`} transform="translate(-1.4 0.5)" />
      </g>
      <path d={SHAPES.delante} fill={`url(#${id}-delante)`} />
    </>
  );
}

/** En un solo color (currentColor): la cinta de delante deja un hueco sobre la de detrás para que se distingan. */
function FlatGlyph({ id }: { id: string }) {
  return (
    <>
      <defs>
        <mask id={`${id}-hueco`} maskUnits="userSpaceOnUse" x="0" y="0" width="100" height="100">
          <rect width="100" height="100" fill="#fff" />
          <path d={SHAPES.delante} fill="#000" stroke="#000" strokeWidth="4" strokeLinejoin="round" transform="translate(-0.6 0)" />
          <rect x="41" y="34" width="20" height="12" fill="#000" />
        </mask>
      </defs>
      <path d={SHAPES.arriba} fill="currentColor" />
      <path d={SHAPES.detras} fill="currentColor" mask={`url(#${id}-hueco)`} />
      <path d={SHAPES.delante} fill="currentColor" />
    </>
  );
}

/** El icono de la app en pequeño: la C a dos tonos sobre su cuadrado azul noche, con un filo claro que lo separa de fondos oscuros. */
function Badge({ id }: { id: string }) {
  return (
    <>
      <defs>
        <linearGradient id={`${id}-fondo`} x1="0" y1="0" x2="0.35" y2="1">
          <stop offset="0" stopColor={TILE.from} />
          <stop offset="1" stopColor={TILE.to} />
        </linearGradient>
      </defs>
      <rect width="100" height="100" rx="23" fill={`url(#${id}-fondo)`} />
      <rect x="1.8" y="1.8" width="96.4" height="96.4" rx="21.2" fill="none" stroke="#fff" strokeOpacity="0.12" strokeWidth="3.6" />
      <g transform="translate(9 7.5) scale(0.85)">
        <ColoredGlyph id={id} />
      </g>
    </>
  );
}

/**
 * Logo de copysse (decorativo: el nombre va al lado como texto).
 * - "mark": isotipo plano en currentColor, para cualquier fondo (el color lo pone `className`, p. ej. text-primary-text).
 * - "badge": el icono de la app (C a dos tonos sobre azul noche); se ve igual en claro y en oscuro.
 */
export function Logo({ variant = "mark", className }: { variant?: "mark" | "badge"; className?: string }) {
  const id = useId();
  return (
    <svg viewBox="0 0 100 100" className={className} aria-hidden="true" focusable="false" data-variant={variant}>
      {variant === "badge" ? <Badge id={id} /> : <FlatGlyph id={id} />}
    </svg>
  );
}
