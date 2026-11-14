import { FlaskConical } from "lucide-react";
import { Badge } from "./ui/badge";

export function ExperimentalBadge({ title = "Herramienta experimental: el formato puede cambiar" }: { title?: string }) {
  return (
    <Badge tone="warn" title={title}>
      <FlaskConical aria-hidden="true" />
      experimental
    </Badge>
  );
}
