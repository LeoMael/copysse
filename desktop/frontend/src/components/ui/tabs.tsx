import type { LucideIcon } from "lucide-react";
import { Tabs as T } from "radix-ui";
import { useState, type ReactNode } from "react";
import { cn } from "../../lib/cn";

export interface TabItem<Id extends string> {
  id: Id;
  label: string;
  icon: LucideIcon;
  /** El contenido de la pestaña: solo se monta la elegida. */
  content: ReactNode;
}

interface Props<Id extends string> {
  /** Qué se elige, para el lector de pantalla («Qué ver en Gestión»). */
  label: string;
  items: TabItem<Id>[];
  /** Con la que se abre; si no está entre las que hay, la primera. */
  initial?: string;
  /** En una pantalla que llena el alto (Page fill): las pestañas se quedan y el contenido se desplaza debajo. */
  fill?: boolean;
}

const TRIGGER = cn(
  "inline-flex h-8 items-center gap-2 rounded-md px-3 text-[0.8125rem] font-medium text-muted-foreground transition-colors [&_svg]:size-4",
  "hover:bg-surface-muted hover:text-foreground",
  "data-[state=active]:bg-primary-soft data-[state=active]:text-primary-soft-foreground",
  "max-sm:px-2.5 max-sm:[&_svg]:hidden",
);

// Hasta los bordes de la pantalla: la barra de desplazamiento queda en el filo y las sombras no se cortan.
const FILL = "fill:relative fill:-mx-(--gutter) fill:-mt-5 fill:min-h-0 fill:flex-1 fill:flex-col fill:overflow-y-auto fill:px-(--gutter) fill:pt-5 fill:pb-6 "
  + "fill:[scrollbar-gutter:stable] fill:data-[state=active]:flex fill:focus-visible:-outline-offset-2";

/**
 * Pestañas de una pantalla (Radix: flechas, Inicio y Fin cambian de pestaña; tablist, tab y tabpanel con sus nombres).
 * En una ventana estrecha pasan a la línea siguiente: nunca se desplaza de lado.
 */
export function Tabs<Id extends string>({ label, items, initial, fill }: Props<Id>) {
  const [value, setValue] = useState<string>(() => items.find((i) => i.id === initial)?.id ?? items[0]!.id);
  return (
    <T.Root value={value} onValueChange={setValue} className={cn("flex min-w-0 flex-col", fill && "fill:min-h-0 fill:flex-1")}>
      <T.List aria-label={label} className="mb-5 flex shrink-0 flex-wrap gap-1 border-b border-border pb-2.5">
        {items.map(({ id, label: text, icon: Icon }) => (
          <T.Trigger key={id} value={id} className={TRIGGER}><Icon aria-hidden="true" /> {text}</T.Trigger>
        ))}
      </T.List>
      {items.map((i) => <T.Content key={i.id} value={i.id} className={cn("min-w-0 rounded-sm focus-visible:outline-offset-4", fill && FILL)}>{i.content}</T.Content>)}
    </T.Root>
  );
}
