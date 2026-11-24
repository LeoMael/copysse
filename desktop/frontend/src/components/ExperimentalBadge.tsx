import { FlaskConical } from "lucide-react";
import { Badge } from "./ui/badge";

export function ExperimentalBadge({ title = "Integración experimental: algunas funciones dependen de formatos que pueden cambiar" }: { title?: string }) {
  return (
    <Badge tone="warn" title={title}>
      <FlaskConical aria-hidden="true" />
      experimental
    </Badge>
  );
}
