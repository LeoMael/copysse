import { Check } from "lucide-react";
import { Checkbox as C } from "radix-ui";
import { useId } from "react";
import { FlowSection } from "../../components/flow/FlowSection";
import { cn } from "../../lib/cn";
import type { What } from "../types";
import { WHAT_ITEMS } from "./whatItems";

interface Props {
  whats: What[];
  onToggle: (what: What) => void;
  /** Lo elegido de cada una, si va con otras («2 conversaciones · 15 MB»). */
  summaries: Partial<Record<What, string | null>>;
}

type CardProps = { item: (typeof WHAT_ITEMS)[number]; checked: boolean; summary: string | null | undefined; onToggle: () => void };

/** Una cosa que se puede llevar: casilla grande, como las opciones de «A dónde». */
function WhatCard({ item: { label, icon: Icon }, checked, summary, onToggle }: CardProps) {
  const id = useId();
  return (
    <C.Root checked={checked} onCheckedChange={onToggle} aria-labelledby={`${id}-t`} aria-describedby={summary ? `${id}-d` : undefined}
      className={cn(
        "group flex h-full w-full items-start gap-3 rounded-lg border border-border bg-surface p-3.5 text-left",
        "transition-[border-color,background-color,box-shadow] hover:border-input hover:bg-surface-muted/60",
        "data-[state=checked]:border-primary data-[state=checked]:bg-primary-soft/40 data-[state=checked]:ring-1 data-[state=checked]:ring-primary",
      )}>
      <span aria-hidden="true" className={cn("mt-0.5 flex size-4 shrink-0 items-center justify-center rounded-[4px] border border-input bg-surface",
        "group-data-[state=checked]:border-primary group-data-[state=checked]:bg-primary group-data-[state=checked]:text-primary-foreground")}>
        <Check className="size-3 opacity-0 group-data-[state=checked]:opacity-100" strokeWidth={3} />
      </span>
      <Icon aria-hidden="true" className="mt-px size-4.5 shrink-0 text-muted-foreground group-data-[state=checked]:text-primary" />
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span id={`${id}-t`} className="text-sm font-medium leading-5">{label}</span>
        {summary && <span id={`${id}-d`} className="text-xs leading-5 wrap-anywhere text-muted-foreground">{summary}</span>}
      </span>
    </C.Root>
  );
}

/** «Qué»: se pueden marcar varias cosas. */
export function WhatSection({ whats, onToggle, summaries }: Props) {
  return (
    <FlowSection n={1} title="Qué" status={whats.length > 0 ? "done" : "active"} description="Marca una o varias cosas: se llevan una tras otra.">
      <div className="@container">
        <div role="group" aria-label="Qué llevar" className="grid gap-2 @lg:grid-cols-3">
          {WHAT_ITEMS.map((item) => (
            <WhatCard key={item.id} item={item} checked={whats.includes(item.id)} summary={summaries[item.id]} onToggle={() => onToggle(item.id)} />
          ))}
        </div>
      </div>
    </FlowSection>
  );
}
