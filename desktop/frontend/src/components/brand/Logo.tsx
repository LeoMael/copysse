import { Fragment, useId } from "react";

type LayerName = "arriba" | "abajo";

interface Layer {
  name: LayerName;
  /** Desplazamiento de la capa (a 30°): las dos se separan en diagonal. */
  shift: string;
  d: string;
  /** Corte en diagonal del trazo vertical, donde se separan las capas. */
  clip: string;
  /** Degradado de marca de la capa (en la rejilla de 100). */
  gradient: { from: string; to: string; y1: number; y2: number };
}

/**
 * Isotipo de copysse, "C de capas": una C hexagonal partida en dos capas desplazadas, violeta arriba y azul abajo
 * (la misma configuración, copiada de un sitio a otro). Rejilla de 100, la misma que packaging/icon/copysse-mark.svg,
 * copysse-mark-color.svg y el icono de la app (copysse.svg); si cambia uno, cambian todos.
 */
const LAYERS: readonly Layer[] = [
  {
    name: "arriba",
    shift: "translate(-4.33 2.5)",
    d: "M75.85 34.5L49 19L22.15 34.5L22.15 81",
    clip: "M-50 -50H150V150H31.23V38.79L-50 85.68Z",
    gradient: { from: "#A47BFF", to: "#7148FF", y1: 19, y2: 50 },
  },
  {
    name: "abajo",
    shift: "translate(4.33 -2.5)",
    d: "M22.15 19L22.15 65.5L49 81L75.85 65.5",
    clip: "M-50 150H150V-50H31.23V43.39L-50 90.28Z",
    gradient: { from: "#3B5BFF", to: "#2F8DFF", y1: 50, y2: 81 },
  },
];

/** Fondo azul noche del icono de la app (el mismo en claro y en oscuro). */
const TILE = { from: "#1A1846", to: "#0B0B24" };

/** Las dos capas; `colored` las pinta con los degradados de marca y, si no, en currentColor. */
function Glyph({ id, colored }: { id: string; colored: boolean }) {
  return (
    <>
      <defs>
        {LAYERS.map(({ name, clip, gradient: g }) => (
          <Fragment key={name}>
            <clipPath id={`${id}-corte-${name}`}>
              <path d={clip} />
            </clipPath>
            {colored && (
              <linearGradient id={`${id}-color-${name}`} gradientUnits="userSpaceOnUse" x1="18" y1={g.y1} x2="80" y2={g.y2}>
                <stop offset="0" stopColor={g.from} />
                <stop offset="1" stopColor={g.to} />
              </linearGradient>
            )}
          </Fragment>
        ))}
      </defs>
      {LAYERS.map(({ name, shift, d }) => (
        <g key={name} transform={shift}>
          <path d={d} fill="none" stroke={colored ? `url(#${id}-color-${name})` : "currentColor"} strokeWidth="16.5"
            strokeLinejoin="miter" strokeMiterlimit="4" strokeLinecap="round" clipPath={`url(#${id}-corte-${name})`} />
        </g>
      ))}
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
      <g transform="translate(10 10) scale(0.8)">
        <Glyph id={id} colored />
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
      {variant === "badge" ? <Badge id={id} /> : <Glyph id={id} colored={false} />}
    </svg>
  );
}
