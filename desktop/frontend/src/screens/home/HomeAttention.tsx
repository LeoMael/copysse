import { Laptop, Server, Users, Wrench, type LucideIcon } from "lucide-react";
import { Callout } from "../../components/Callout";
import { Button } from "../../components/ui/button";
import { Card } from "../../components/ui/card";
import { Skeleton } from "../../components/ui/skeleton";
import { StatusDot } from "../../components/ui/status-dot";
import type { Navigate } from "../types";
import type { Attention } from "./homeSummary";
import { useAttention } from "./useAttention";

const ICON: Record<Attention["id"], LucideIcon> = { setup: Wrench, accounts: Users, checks: Laptop, server: Server };

function Item({ item, onGo }: { item: Attention; onGo: () => void }) {
  const Icon = ICON[item.id];
  return (
    <li className="flex flex-wrap items-center gap-x-3.5 gap-y-2 px-4 py-3">
      <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-surface-muted text-muted-foreground ring-1 ring-inset ring-border [&_svg]:size-4.5">
        <Icon aria-hidden="true" />
      </span>
      <span className="flex min-w-48 flex-1 flex-col">
        <span className="flex items-center gap-2 text-sm font-semibold leading-5"><StatusDot tone={item.tone} />{item.title}</span>
        <span className="text-[0.8125rem] leading-5 text-muted-foreground">{item.detail}</span>
      </span>
      <Button size="sm" onClick={onGo} aria-label={`${item.action}: ${item.title}`}>{item.action}</Button>
    </li>
  );
}

/** «Pide atención»: cada cosa con su botón; si no hay nada, lo dice. */
export function HomeAttention({ onNavigate }: { onNavigate: Navigate }) {
  const { items, loading } = useAttention();
  if (loading && items.length === 0) return <Skeleton className="h-20" role="status" aria-label="Comprobando…" />;
  if (items.length === 0) return <Callout tone="ok"><p role="status">Todo en orden: nada te pide hacer algo ahora.</p></Callout>;
  return <Card><ul className="divide-y divide-border">{items.map((i) => <Item key={i.id} item={i} onGo={() => onNavigate(i.to)} />)}</ul></Card>;
}
