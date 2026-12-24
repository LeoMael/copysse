import { FolderLock, FolderOpen, Lock, LockOpen, MonitorSmartphone, Plus, Trash2 } from "lucide-react";
import { useState } from "react";
import type { Bridge } from "../../../bridge/api";
import type { Workspace } from "../../../bridge/workspaceTypes";
import { EmptyState } from "../../../components/EmptyState";
import { ErrorNote } from "../../../components/ErrorNote";
import { OpDialog } from "../../../components/op/OpDialog";
import { PanelBar } from "../../../components/shell/PanelBar";
import { ReloadButton } from "../../../components/shell/ReloadButton";
import { Badge, type BadgeTone } from "../../../components/ui/badge";
import { Button } from "../../../components/ui/button";
import { Card } from "../../../components/ui/card";
import { Skeleton } from "../../../components/ui/skeleton";
import { NewWorkspaceDialog } from "../../../components/workspace/NewWorkspaceDialog";
import { OpenWorkspaceDialog } from "../../../components/workspace/OpenWorkspaceDialog";
import { useWorkspaces } from "../../../hooks/spaceQueries";
import { useOperation } from "../../../hooks/useOperation";
import { spaceState, spaceText, type SpaceState } from "../../../lib/workspaces";
import type { Navigate } from "../../types";
import { NoOwnServer } from "../NoOwnServer";
import type { ServerTabProps } from "../types";
import { LooseSection } from "./LooseSection";

const STATE: Record<SpaceState, { label: string; tone: BadgeTone }> = {
  open: { label: "Con frase", tone: "ok" },
  locked: { label: "Sin abrir aquí", tone: "neutral" },
  plain: { label: "Sin cifrar", tone: "warn" },
  downgraded: { label: "Cambió en el servidor", tone: "danger" },
};

interface RowProps {
  space: Workspace;
  busy: boolean;
  onOpen: () => void;
  onPair: () => void;
  onRemove: () => void;
  onChats: () => void;
}

function WorkspaceRow({ space: w, busy, onOpen, onPair, onRemove, onChats }: RowProps) {
  const state = spaceState(w);
  const Icon = w.encrypted ? Lock : LockOpen;
  return (
    <li aria-label={w.name} className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3">
      <Icon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
      <span className="flex min-w-48 flex-1 flex-col">
        <span className="flex flex-wrap items-center gap-2 text-sm font-medium">{w.name}{w.lastUsed && <Badge tone="accent">El último usado</Badge>}</span>
        <span className="text-xs text-muted-foreground">{spaceText(w)}</span>
        {w.error && <span className="text-xs text-danger">No se pudo leer: {w.error}</span>}
        {state === "downgraded" && <span className="text-xs text-danger">Este equipo lo conocía con frase y ahora sale sin cifrar: copysse no lo usa.</span>}
      </span>
      <Badge tone={STATE[state].tone}>{STATE[state].label}</Badge>
      <span className="ml-auto flex flex-wrap gap-1.5">
        {state === "locked" && <Button size="sm" variant="primary" disabled={busy} onClick={onOpen} aria-label={`Abrir «${w.name}» con tu frase`}><FolderOpen aria-hidden="true" /> Abrir con tu frase…</Button>}
        {(state === "open" || state === "plain") && <Button size="sm" disabled={busy} onClick={onChats} aria-label={`Ver lo de «${w.name}»`}>Ver</Button>}
        {state === "open" && <Button size="sm" variant="ghost" disabled={busy} onClick={onPair} aria-label={`Dar acceso a otro equipo a «${w.name}»`}><MonitorSmartphone aria-hidden="true" /> Dar acceso a otro equipo…</Button>}
        <Button size="sm" variant="ghost" className="text-danger hover:bg-danger-soft" disabled={busy} onClick={onRemove} aria-label={`Borrar «${w.name}»`}><Trash2 aria-hidden="true" /> Borrar</Button>
      </span>
    </li>
  );
}

function WorkspacesPanel({ server, onNavigate }: { server: string; onNavigate: Navigate }) {
  const list = useWorkspaces(server, true);
  const op = useOperation();
  const [dialog, setDialog] = useState<{ open: string } | "new" | null>(null);
  const [title, setTitle] = useState("");
  const run = (what: string, start: (b: Bridge) => Promise<string>) => { setTitle(what); void op.run(start); };
  const spaces = list.data?.workspaces;
  const create = <Button variant="primary" onClick={() => setDialog("new")}><Plus aria-hidden="true" /> Crear un workspace</Button>;
  return (
    <div className="flex flex-col gap-6">
      <section aria-label="Tus workspaces" className="flex flex-col gap-4">
        <PanelBar text="Carpetas tuyas para conversaciones, skills y cuentas. Con frase, el servidor no puede leerlas.">
          <ReloadButton query={list} label="Volver a mirar" />{spaces && spaces.length > 0 && create}
        </PanelBar>
        <ErrorNote message={list.error} todo="comprueba en Estado que el servidor responde y pulsa «Volver a mirar»." />
        {list.loading && <div role="status" aria-label="Mirando tus workspaces…"><Skeleton className="h-28" /></div>}
        {spaces?.length === 0 && <EmptyState icon={<FolderLock />} title={`Aún no hay ningún workspace en ${server}.`} action={create}>Crea el primero para guardar lo tuyo y seguirlo en otro equipo.</EmptyState>}
        {spaces && spaces.length > 0 && (
          <Card><ul aria-label="Workspaces" className="divide-y divide-border">
            {spaces.map((w) => <WorkspaceRow key={w.name} space={w} busy={op.state.phase !== "idle"} onOpen={() => setDialog({ open: w.name })}
              onPair={() => run(`Dar acceso a «${w.name}»`, (b) => b.StartWorkspacePair(server, w.name))}
              onRemove={() => run("Borrar un workspace", (b) => b.StartWorkspaceRemove(server, w.name))} onChats={() => onNavigate({ screen: "server", tab: "chats", space: w.name })} />)}
          </ul></Card>
        )}
      </section>
      <LooseSection server={server} />
      {dialog === "new" && <NewWorkspaceDialog server={server} onClose={() => setDialog(null)} />}
      {dialog !== null && dialog !== "new" && <OpenWorkspaceDialog server={server} name={dialog.open} onClose={() => setDialog(null)} />}
      <OpDialog title={title} op={op} />
    </div>
  );
}

/** Servidor → Workspaces: crear, abrir con su frase, ver y borrar; debajo, lo que está suelto. */
export function ServerWorkspaces({ server, onNavigate }: ServerTabProps) {
  if (!server) return <NoOwnServer onNavigate={onNavigate}>Los workspaces son tuyos; en un grupo solo se comparten conversaciones.</NoOwnServer>;
  return <WorkspacesPanel key={server.name} server={server.name} onNavigate={onNavigate} />;
}
