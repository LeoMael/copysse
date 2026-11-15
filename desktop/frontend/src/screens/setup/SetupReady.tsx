import { CircleCheck, House } from "lucide-react";
import type { SetupItem } from "../../bridge/setupTypes";
import { Button } from "../../components/ui/button";
import { Card, CardFooter } from "../../components/ui/card";

/** Preparar este equipo cuando no falta nada: qué está ya en su sitio y un solo botón para volver a Inicio. */
export function SetupReady({ items, onHome }: { items: SetupItem[]; onHome: () => void }) {
  return (
    <Card>
      <div className="flex flex-col gap-3 px-5 py-5">
        <p className="flex items-center gap-2 text-[15px] font-semibold" role="status">
          <span className="text-success" aria-hidden="true">✓</span>Este equipo ya está listo
        </p>
        {items.length > 0 ? (
          <>
            <p className="text-sm text-muted-foreground">Ya está en su sitio:</p>
            <ul className="flex flex-col gap-1.5 text-sm">
              {items.map((s) => (
                <li key={s.id} className="flex items-start gap-2">
                  <CircleCheck className="mt-0.5 size-4 shrink-0 text-success" aria-hidden="true" />{s.title}
                </li>
              ))}
            </ul>
          </>
        ) : (
          <p className="text-sm text-muted-foreground">copysse no necesita nada más en este equipo.</p>
        )}
      </div>
      <CardFooter>
        <Button variant="primary" onClick={onHome}><House aria-hidden="true" /> Ir a Inicio</Button>
      </CardFooter>
    </Card>
  );
}
