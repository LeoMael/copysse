import { Laptop, Pencil } from "lucide-react";
import { useState } from "react";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { Button } from "../../components/ui/button";
import { Card } from "../../components/ui/card";
import { Skeleton } from "../../components/ui/skeleton";
import { useDevice } from "../../hooks/sessionQueries";
import { useOperation } from "../../hooks/useOperation";
import { listText } from "../../lib/format";
import { DeviceNameDialog } from "./DeviceNameDialog";

/** El nombre fijo de este equipo (el que verán tus otros equipos en lo que subas) y cómo cambiarlo. */
export function DeviceName() {
  const device = useDevice();
  const op = useOperation();
  const [editing, setEditing] = useState(false);
  const d = device.data;
  const rename = (name: string) => { setEditing(false); void op.run((b) => b.StartDeviceRename(name)); };
  return (
    <section aria-label="Nombre de este equipo" className="flex flex-col gap-3">
      <ErrorNote message={device.error} todo="vuelve a abrir esta pantalla; si sigue, mira el diagnóstico de abajo." />
      {device.loading && <div role="status" aria-label="Cargando…"><Skeleton className="h-16" /></div>}
      {d && (
        <Card className="flex flex-wrap items-center gap-x-3 gap-y-2 px-5 py-4">
          <Laptop className="size-5 shrink-0 text-muted-foreground" aria-hidden="true" />
          <div className="flex min-w-60 flex-1 flex-col">
            <p className="text-sm font-medium">{d.name}</p>
            <p className="text-[0.8125rem] text-muted-foreground">
              Así aparece este equipo en lo que subes a tu servidor, aunque cambie su nombre de red.
              {d.aliases.length > 0 && ` También es tuyo lo que pone ${listText(d.aliases, "o")}: sus nombres de antes.`}
            </p>
          </div>
          <Button disabled={op.state.phase !== "idle"} onClick={() => setEditing(true)}><Pencil aria-hidden="true" /> Cambiar el nombre…</Button>
        </Card>
      )}
      {editing && d && <DeviceNameDialog name={d.name} onSubmit={rename} onClose={() => setEditing(false)} />}
      <OpDialog title="Cambiar el nombre de este equipo" op={op} />
    </section>
  );
}
