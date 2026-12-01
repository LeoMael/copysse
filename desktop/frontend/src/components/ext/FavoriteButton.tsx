import { Star } from "lucide-react";
import { errorMessage } from "../../bridge/errors";
import type { ExtKind } from "../../bridge/extTypes";
import { useSetFavorite } from "../../hooks/extQueries";
import { cn } from "../../lib/cn";
import { useToasts } from "../toasts/ToastProvider";
import { Button } from "../ui/button";

/** La estrella de favorita (vale para ese nombre en todas las cuentas). */
export function FavoriteButton({ ext }: { ext: { kind: ExtKind; name: string; favorite: boolean } }) {
  const set = useSetFavorite();
  const toast = useToasts();
  const toggle = () => set(ext, !ext.favorite).catch((e: unknown) => toast("error", errorMessage(e)));
  return (
    <Button size="icon" variant="ghost" aria-pressed={ext.favorite} aria-label={`Favorita «${ext.name}»`} title={ext.favorite ? "Quitar de favoritas" : "Marcar como favorita"}
      onClick={toggle}>
      <Star aria-hidden="true" className={cn(ext.favorite ? "fill-warning text-warning" : "text-muted-foreground")} />
    </Button>
  );
}
