import type { ReactNode } from "react";

export type Fact = [label: string, value: ReactNode];

/** Datos cortos con su nombre, en columnas; los vacíos no salen. */
export function Facts({ items, label }: { items: Fact[]; label: string }) {
  return (
    <dl aria-label={label} className="grid grid-cols-[repeat(auto-fill,minmax(7rem,1fr))] gap-x-4 gap-y-2 text-[0.8125rem]">
      {items.filter(([, v]) => v !== "" && v !== null && v !== undefined && v !== false).map(([name, value]) => (
        <div key={name} className="flex min-w-0 flex-col">
          <dt className="text-xs text-muted-foreground">{name}</dt>
          <dd className="[overflow-wrap:anywhere]">{value}</dd>
        </div>
      ))}
    </dl>
  );
}
