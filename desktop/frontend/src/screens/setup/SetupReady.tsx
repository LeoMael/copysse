import { CircleCheck } from "lucide-react";
import type { SetupItem } from "../../bridge/setupTypes";
import { Callout } from "../../components/Callout";
import { Disclosure } from "../../components/ui/collapsible";

/** Preparar este equipo cuando no falta nada: que está listo y, plegado, lo que ya está en su sitio. */
export function SetupReady({ items }: { items: SetupItem[] }) {
  return (
    <Callout tone="ok" title={<span role="status">Este equipo ya está listo</span>}>
      <p className="text-[0.8125rem] text-muted-foreground">copysse no necesita nada más en este equipo.</p>
      {items.length > 0 && (
        <Disclosure label={`Ya está en su sitio (${items.length})`}>
          <ul className="flex flex-col gap-1.5 text-sm">
            {items.map((s) => (
              <li key={s.id} className="flex items-start gap-2">
                <CircleCheck className="mt-0.5 size-4 shrink-0 text-success" aria-hidden="true" />{s.title}
              </li>
            ))}
          </ul>
        </Disclosure>
      )}
    </Callout>
  );
}
