import { CircleCheck, House } from "lucide-react";
import type { SetupItem } from "../../bridge/setupTypes";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";

/** Preparar este equipo cuando no falta nada: qué está ya en su sitio y un solo botón para volver a Inicio. */
export function SetupReady({ items, onHome }: { items: SetupItem[]; onHome: () => void }) {
  return (
    <SuccessPanel title="Este equipo ya está listo" label="Listo"
      description={items.length > 0 ? "Ya está en su sitio:" : "copysse no necesita nada más en este equipo."}
      actions={<Button variant="primary" onClick={onHome}><House aria-hidden="true" /> Ir a Inicio</Button>}>
      {items.length > 0 && (
        <ul className="flex flex-col gap-1.5 text-sm">
          {items.map((s) => (
            <li key={s.id} className="flex items-start gap-2">
              <CircleCheck className="mt-0.5 size-4 shrink-0 text-success" aria-hidden="true" />{s.title}
            </li>
          ))}
        </ul>
      )}
    </SuccessPanel>
  );
}
