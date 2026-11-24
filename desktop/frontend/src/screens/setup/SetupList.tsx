import { Wrench } from "lucide-react";
import type { SetupItem } from "../../bridge/setupTypes";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import { Card } from "../../components/ui/card";
import { SetupItemRow } from "./SetupItemRow";

interface Props {
  items: SetupItem[];
  chosen: string[];
  toggle: (id: string, on: boolean) => void;
  /** Algo de lo elegido pide permisos de administrador. */
  admin: boolean;
  busy: boolean;
  onPrepare: () => void;
  onLater: () => void;
}

/** Los pasos agrupados: lo que hace falta (ya marcado), lo opcional y lo que no se puede hacer desde aquí. */
function groups(items: SetupItem[]): [string, SetupItem[]][] {
  const list: [string, SetupItem[]][] = [
    ["Hace falta", items.filter((s) => !s.blocked && s.needed)],
    ["Opcional", items.filter((s) => !s.blocked && !s.needed)],
    ["No se puede hacer desde aquí", items.filter((s) => s.blocked)],
  ];
  return list.filter(([, l]) => l.length > 0);
}

/** Lo que se puede preparar, con lo necesario ya marcado, y la barra con «Preparar» siempre a la vista. */
export function SetupList({ items, chosen, toggle, admin, busy, onPrepare, onLater }: Props) {
  return (
    <>
      <Card className="overflow-hidden">
        <fieldset>
          <legend className="sr-only">Qué preparar</legend>
          {groups(items).map(([title, list]) => (
            <section key={title} aria-label={title} className="border-b border-border last:border-b-0">
              <h2 className="border-b border-border bg-surface-muted/50 px-5 py-2 text-xs font-semibold uppercase tracking-[0.05em] text-muted-foreground">{title}</h2>
              <ul className="divide-y divide-border">
                {list.map((s) => <SetupItemRow key={s.id} item={s} checked={chosen.includes(s.id)} onToggle={(on) => toggle(s.id, on)} />)}
              </ul>
            </section>
          ))}
        </fieldset>
      </Card>
      <ActionBar hint={admin ? "Lo marcado con «administrador» pide permisos una sola vez, al principio." : "Nada de esto necesita permisos de administrador."}>
        <Button onClick={onLater}>Ahora no</Button>
        <Button variant="primary" disabled={chosen.length === 0 || busy} onClick={onPrepare}><Wrench aria-hidden="true" /> Preparar</Button>
      </ActionBar>
    </>
  );
}
