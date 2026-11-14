// Ventana de filas visibles para listas largas (sin dependencias): filas de alto fijo, se pintan solo las
// que caben en la vista más un margen. Por debajo del umbral se pintan todas.

export const VIRTUALIZE_FROM = 200;

export interface RowWindow {
  /** Primera fila pintada (índice). */
  start: number;
  /** Una más que la última fila pintada. */
  end: number;
  /** Espacio vacío antes y después (px), para que la barra de desplazamiento sea la de la lista entera. */
  padTop: number;
  padBottom: number;
}

export function rowWindow(count: number, rowHeight: number, scrollTop: number, viewport: number, overscan = 8): RowWindow {
  if (count < VIRTUALIZE_FROM) return { start: 0, end: count, padTop: 0, padBottom: 0 };
  const first = Math.floor(Math.max(0, scrollTop) / rowHeight);
  const visible = Math.ceil(viewport / rowHeight);
  const start = Math.max(0, Math.min(count, first - overscan));
  const end = Math.min(count, first + visible + overscan);
  return { start, end, padTop: start * rowHeight, padBottom: (count - end) * rowHeight };
}
