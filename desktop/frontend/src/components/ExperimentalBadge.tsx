export function ExperimentalBadge({ title = "Herramienta experimental: el formato puede cambiar" }: { title?: string }) {
  return (
    <span className="badge badge-warn" title={title}>
      experimental
    </span>
  );
}
