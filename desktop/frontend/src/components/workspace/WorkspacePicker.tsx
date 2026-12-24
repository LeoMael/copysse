import { FolderOpen, Lock, LockOpen, Package, Plus, UsersRound, type LucideIcon } from "lucide-react";
import { useState } from "react";
import type { Destinations } from "../../hooks/useDestinations";
import type { Destination } from "../../lib/destinations";
import { Callout } from "../Callout";
import { ErrorNote } from "../ErrorNote";
import { Button } from "../ui/button";
import { Segment, Segmented } from "../ui/segmented";
import { Skeleton } from "../ui/skeleton";
import { NewWorkspaceDialog } from "./NewWorkspaceDialog";
import { OpenWorkspaceDialog } from "./OpenWorkspaceDialog";

function iconOf(d: Destination): LucideIcon {
  if (d.team) return UsersRound;
  if (d.kind === "loose") return Package;
  return d.plain ? LockOpen : Lock;
}

/** Lo que hay que saber del elegido: aún cerrado, sin cifrar o cambiado en el servidor. */
function PlaceNote({ d, onOpen }: { d: Destination; onOpen: () => void }) {
  if (d.locked) {
    return (
      <Callout tone="info" title={`«${d.space}» aún no está abierto en este equipo`}>
        <p className="text-[0.8125rem]">Va con frase: escríbela una vez y este equipo ya no la vuelve a pedir.</p>
        <div><Button size="sm" onClick={onOpen}><FolderOpen aria-hidden="true" /> Abrir con tu frase…</Button></div>
      </Callout>
    );
  }
  if (d.downgraded) {
    return (
      <Callout tone="danger" title={`«${d.space}» ha cambiado en el servidor`}>
        Este equipo lo conocía con frase y ahora sale sin cifrar: copysse no lo usa. Si no lo cambiaste tú, alguien tocó el servidor.
      </Callout>
    );
  }
  if (!d.plain) return null;
  return <Callout tone="warn" title={`«${d.space}» va sin cifrar`}>Quien administre {d.server}, o entre con ese usuario, puede leer lo que haya dentro y cambiarlo.</Callout>;
}

interface Props {
  dest: Destinations;
  /** «Dónde» al llevar y al mirar; «De dónde» al traer. */
  label?: string;
}

/** «Dónde»: el workspace, el grupo o suelto (si hay dónde elegir), y lo que falta para poder usarlo. */
export function WorkspacePicker({ dest, label = "Dónde" }: Props) {
  const [dialog, setDialog] = useState<"open" | "new" | null>(null);
  const { list, current, server } = dest;
  if (dest.loading) return <div role="status" aria-label="Mirando tus workspaces…"><Skeleton className="h-8 max-w-80" /></div>;
  const none = server !== "" && !dest.spacesError && !list.some((d) => d.kind === "space");
  return (
    <div className="flex min-w-0 flex-col gap-3">
      {list.length > 1 && current && (
        <div className="flex flex-col gap-1.5">
          <p className="text-[0.8125rem] font-medium leading-5" aria-hidden="true">{label}</p>
          <Segmented label={label}>
            {list.map((d) => {
              const Icon = iconOf(d);
              return <Segment key={d.key} active={d.key === current.key} onClick={() => dest.set(d.key)}><Icon aria-hidden="true" /> {d.label}</Segment>;
            })}
          </Segmented>
        </div>
      )}
      <ErrorNote message={dest.spacesError && `No se pudieron mirar tus workspaces: ${dest.spacesError}`} todo="comprueba en Servidor → Estado que responde." />
      {none && (
        <Callout title={`Aún no tienes ningún workspace en ${server}`}>
          <p className="text-[0.8125rem]">Es la carpeta donde se guarda lo tuyo: con frase, solo lo lees tú.</p>
          <div><Button size="sm" onClick={() => setDialog("new")}><Plus aria-hidden="true" /> Crear un workspace…</Button></div>
        </Callout>
      )}
      {current && <PlaceNote d={current} onOpen={() => setDialog("open")} />}
      {dialog === "new" && <NewWorkspaceDialog server={server} onClose={() => setDialog(null)} />}
      {dialog === "open" && current?.space && <OpenWorkspaceDialog server={current.server} name={current.space} onClose={() => setDialog(null)} />}
    </div>
  );
}
