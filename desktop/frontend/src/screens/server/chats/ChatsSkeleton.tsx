import { Skeleton } from "../../../components/ui/skeleton";

export function ChatsSkeleton() {
  return <div role="status" aria-label="Mirando el servidor…" className="flex flex-col gap-2"><Skeleton className="h-14" /><Skeleton className="h-14" /><Skeleton className="h-14" /></div>;
}
