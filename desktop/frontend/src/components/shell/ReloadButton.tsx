import { RefreshCw } from "lucide-react";
import { cn } from "../../lib/cn";
import { Button } from "../ui/button";

/** Volver a pedir lo que se ve, sin vaciar la vista. */
export function ReloadButton({ query, label }: { query: { reload: () => void; fetching: boolean }; label: string }) {
  return (
    <Button onClick={query.reload} disabled={query.fetching}>
      <RefreshCw className={cn(query.fetching && "animate-spin")} aria-hidden="true" /> {label}
    </Button>
  );
}
