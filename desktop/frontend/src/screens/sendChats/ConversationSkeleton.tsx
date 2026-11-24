import { Skeleton } from "../../components/ui/skeleton";

/** Mientras llega la lista: su misma forma (cabecera y filas), sin saltos al aparecer. */
export function ConversationSkeleton() {
  return (
    <div className="overflow-hidden rounded-lg border border-border" role="status" aria-label="Cargando conversaciones…">
      <div className="flex h-10 items-center gap-3 border-b border-border bg-surface-muted/60 px-4"><Skeleton className="h-4 w-32" /></div>
      {[0, 1, 2, 3].map((i) => (
        <div key={i} className="flex h-14 items-center gap-3 border-b border-border px-4 last:border-b-0">
          <Skeleton className="size-4 rounded-[4px]" />
          <div className="flex flex-1 flex-col gap-1.5"><Skeleton className="h-3.5 w-2/5" /><Skeleton className="h-3 w-1/4" /></div>
          <Skeleton className="h-3 w-12" />
        </div>
      ))}
    </div>
  );
}
