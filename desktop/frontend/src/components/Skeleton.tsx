/** Esqueleto de carga: bloques grises mientras llegan los datos. */
export function Skeleton({ rows = 3, label = "Cargando…" }: { rows?: number; label?: string }) {
  return (
    <div className="skeleton" role="status" aria-label={label}>
      {Array.from({ length: rows }, (_, i) => (
        <div key={i} className="skeleton-row" />
      ))}
    </div>
  );
}
