import { Server as ServerIcon, Trash2 } from "lucide-react";
import type { Server } from "../../../bridge/serverTypes";
import { Badge } from "../../../components/ui/badge";
import { Button } from "../../../components/ui/button";
import { Card } from "../../../components/ui/card";
import { Disclosure } from "../../../components/ui/collapsible";
import { listText } from "../../../lib/format";

/** Qué servidor es, con qué usuario entra copysse y, plegado, dónde guarda las cosas. */
export function ServerCard({ server, onRemove, busy }: { server: Server; onRemove: () => void; busy: boolean }) {
  return (
    <Card className="flex flex-col gap-3 px-5 py-4">
      <div className="flex flex-wrap items-start gap-3">
        <span className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary-soft-foreground [&_svg]:size-5">
          <ServerIcon aria-hidden="true" />
        </span>
        <div className="flex min-w-0 flex-1 basis-56 flex-col gap-0.5">
          <h2 className="flex items-center gap-2 text-[0.9375rem] font-semibold leading-6">{server.name}{server.default && <Badge tone="accent">Por defecto</Badge>}</h2>
          <p className="text-[0.8125rem] text-muted-foreground">
            copysse entra como <code className="rounded bg-surface-muted px-1 py-0.5">{server.target}</code>, con la llave de este equipo.
          </p>
        </div>
        <Button size="sm" variant="ghost" onClick={onRemove} disabled={busy} aria-label={`Quitar ${server.name} de este equipo…`}>
          <Trash2 aria-hidden="true" /> Quitar de este equipo…
        </Button>
      </div>
      <Disclosure label="Detalles">
        <dl className="grid gap-x-6 gap-y-1 text-[0.8125rem] sm:grid-cols-[auto_1fr]">
          <dt className="text-muted-foreground">Almacén en el servidor</dt><dd><code>{server.hubDir}</code></dd>
          <dt className="text-muted-foreground">Espacios conectados aquí</dt><dd>{listText(server.spaces, "y") || "Ninguno"}</dd>
        </dl>
      </Disclosure>
    </Card>
  );
}
