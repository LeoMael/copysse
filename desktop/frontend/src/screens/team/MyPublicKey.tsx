import { KeyRound } from "lucide-react";
import { Callout } from "../../components/Callout";
import { CommandBox } from "../../components/CommandBox";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { useMyKey, type MyKey } from "./useMyKey";

function KeyView({ k }: { k: MyKey }) {
  const { data, error, loading } = k.key;
  const busy = k.op.state.phase === "starting" || k.op.state.phase === "running";
  if (loading) return <div role="status" aria-label="Buscando tu llave…"><Skeleton className="h-10" /></div>;
  if (error) return <ErrorNote message={error} todo="vuelve a abrir «Unirme a un grupo»." />;
  if (!data?.found) {
    return (
      <Callout tone="warn" title="Este equipo aún no tiene llave ssh.">
        <p>copysse puede crear una solo para esto (~/.ssh/copysse_ed25519). Antes te pedirá que lo confirmes.</p>
        <div><Button size="sm" disabled={busy} onClick={k.create}><KeyRound aria-hidden="true" /> Crear mi llave…</Button></div>
      </Callout>
    );
  }
  return (
    <div className="flex flex-col gap-1.5">
      <CommandBox command={data.public} label="Tu llave pública" />
      <p className="text-xs text-muted-foreground">
        Es el archivo <code>{data.path}</code>. Puedes pasársela por correo o por chat: es pública.
      </p>
    </div>
  );
}

/** Tu llave pública ssh, a petición: para copiarla y pasársela a quien administra el servidor; si no hay, crearla (con confirmación). */
export function MyPublicKey() {
  const k = useMyKey();
  return (
    <div className="flex flex-col gap-2">
      {k.shown ? <KeyView k={k} /> : (
        <div><Button size="sm" onClick={k.show}><KeyRound aria-hidden="true" /> Mostrar mi llave pública</Button></div>
      )}
      <OpDialog title="Crear mi llave" op={k.op} inlineDone />
    </div>
  );
}
