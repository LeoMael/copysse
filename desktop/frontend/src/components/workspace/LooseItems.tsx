import { ArrowDownToLine, KeyRound, MessagesSquare, Play, Puzzle, Trash2, type LucideIcon } from "lucide-react";
import { useState } from "react";
import type { LooseItem, LooseKind } from "../../bridge/workspaceTypes";
import { useLooseList } from "../../hooks/spaceQueries";
import { useOperation } from "../../hooks/useOperation";
import { formatDate, formatRelative, formatSize } from "../../lib/format";
import { looseExpired, looseKind, looseTitle } from "../../lib/loose";
import { toolName } from "../../lib/tools";
import { ErrorNote } from "../ErrorNote";
import { OpDialog } from "../op/OpDialog";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { Card } from "../ui/card";
import { Skeleton } from "../ui/skeleton";
import { LoosePullDialog } from "./LoosePullDialog";
import { RunDialog } from "./RunDialog";

const ICON: Record<LooseKind, LucideIcon> = { chat: MessagesSquare, skill: Puzzle, account: KeyRound };

interface RowProps {
  item: LooseItem;
  busy: boolean;
  onPull: () => void;
  onRemove?: () => void;
  onRun?: () => void;
}

/** Lo que se sabe de una: con frase, solo qué es, su nombre, su fecha y su tamaño. */
function LooseRow({ item: x, busy, onPull, onRemove, onRun }: RowProps) {
  const Icon = ICON[x.kind];
  const title = looseTitle(x);
  const expired = looseExpired(x);
  const meta = [looseKind(x.kind), x.tool && toolName(x.tool), x.project && `proyecto ${x.project}`, x.by && `de ${x.by}`, formatSize(x.size)].filter(Boolean).join(" · ");
  return (
    <li aria-label={title} className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3">
      <Icon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
      <span className="flex min-w-48 flex-1 flex-col">
        <span className="text-sm font-medium break-words">{title}</span>
        <span className="text-xs text-muted-foreground">
          {meta} · subida {formatRelative(x.createdAt)} (<time dateTime={x.createdAt}>{formatDate(x.createdAt)}</time>)
          {x.expiresAt && ` · ${expired ? "caducó" : "caduca"} ${formatRelative(x.expiresAt)}`}
        </span>
      </span>
      <Badge tone={x.mode === "plain" ? "warn" : "ok"}>{x.mode === "plain" ? "Sin cifrar" : "Con frase"}</Badge>
      <span className="ml-auto flex gap-1.5">
        <Button size="sm" disabled={busy || expired} onClick={onPull} aria-label={`Bajar «${title}»`}><ArrowDownToLine aria-hidden="true" /> Bajar</Button>
        {onRun && <Button size="sm" variant="ghost" disabled={busy || expired} onClick={onRun} aria-label={`Usar en el servidor «${title}»`}><Play aria-hidden="true" /> Usar en el servidor</Button>}
        {onRemove && (
          <Button size="sm" variant="ghost" className="text-danger hover:bg-danger-soft" disabled={busy} onClick={onRemove} aria-label={`Borrar «${title}»`}>
            <Trash2 aria-hidden="true" /> Borrar
          </Button>
        )}
      </span>
    </li>
  );
}

interface Props {
  server: string;
  /** Solo de un tipo (Traer). */
  kind?: LooseKind;
  /** También borrarlas del servidor y usar allí las conversaciones. */
  removable?: boolean;
}

/** Lo suelto del servidor, lo más nuevo primero: bajar cada cosa (con su frase, si la lleva) y, si se ofrece, borrarla. */
export function LooseItems({ server, kind, removable = false }: Props) {
  const list = useLooseList(server);
  const op = useOperation();
  const [pulling, setPulling] = useState<LooseItem | null>(null);
  const [running, setRunning] = useState<LooseItem | null>(null);
  const [title, setTitle] = useState("");
  const items = list.data?.filter((x) => !kind || x.kind === kind);
  const remove = (x: LooseItem) => {
    setTitle("Borrar del servidor");
    void op.run((b) => b.StartLooseRemove(server, [x.id]));
  };
  return (
    <>
      <ErrorNote message={list.error} todo="comprueba en Servidor → Estado que responde." />
      {list.loading && <div role="status" aria-label="Mirando lo suelto…"><Skeleton className="h-14" /></div>}
      {items?.length === 0 && <p className="text-[0.8125rem] text-muted-foreground">No hay nada suelto.</p>}
      {items && items.length > 0 && (
        <Card><ul aria-label="Suelto en el servidor" className="divide-y divide-border">
          {items.map((x) => <LooseRow key={x.id} item={x} busy={op.state.phase !== "idle"} onPull={() => setPulling(x)} onRemove={removable ? () => remove(x) : undefined}
            onRun={removable && x.kind === "chat" ? () => setRunning(x) : undefined} />)}
        </ul></Card>
      )}
      {pulling && <LoosePullDialog server={server} item={pulling} onClose={() => setPulling(null)}
        onPull={(req, secret) => { setPulling(null); setTitle("Bajar del servidor"); void op.run((b) => b.StartLoosePull(req, secret)); }} />}
      {running && <RunDialog server={server} space="" chat={running.id} title={looseTitle(running)} account="" locked={running.mode === "passphrase"} onClose={() => setRunning(null)}
        onRun={(req, secret) => { setRunning(null); setTitle(`Usar en ${server}`); void op.run((b) => b.StartServerRun(req, secret)); }} />}
      <OpDialog title={title} op={op} />
    </>
  );
}
