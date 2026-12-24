import { ArrowUpFromLine, Puzzle, SearchX } from "lucide-react";
import { useState } from "react";
import type { ExtKind, RemoteExt } from "../../../bridge/extTypes";
import { EmptyState } from "../../../components/EmptyState";
import { ErrorNote } from "../../../components/ErrorNote";
import { ExtFilters } from "../../../components/ext/ExtFilters";
import { RemoteExtViewer } from "../../../components/ext/ExtViewer";
import { matchesExt, NO_FILTER } from "../../../components/ext/extView";
import { OpDialog } from "../../../components/op/OpDialog";
import { PanelBar } from "../../../components/shell/PanelBar";
import { ReloadButton } from "../../../components/shell/ReloadButton";
import { SplitView } from "../../../components/shell/SplitView";
import { Button } from "../../../components/ui/button";
import { Card } from "../../../components/ui/card";
import { Skeleton } from "../../../components/ui/skeleton";
import { useRemoteExts } from "../../../hooks/extQueries";
import { useOperation } from "../../../hooks/useOperation";
import { countText, formatSize } from "../../../lib/format";
import { toolName } from "../../../lib/tools";
import { InSpace } from "../../../components/workspace/InSpace";
import type { Destination } from "../../../lib/destinations";
import type { Navigate } from "../../types";
import { NoOwnServer } from "../NoOwnServer";
import type { ServerTabProps } from "../types";
import { PullDialog } from "./PullDialog";
import { StoredSkillRow } from "./StoredSkillRow";

const REMOVE_HINT = "Lo de este equipo no se tocó. Pulsa «Volver a mirar» para ver lo que sigue en el servidor.";
const uniq = <T,>(xs: T[]) => [...new Set(xs)];

type Doing = "pull" | "remove";
const TITLE: Record<Doing, string> = { pull: "Bajar del servidor", remove: "Borrar del servidor" };

/** Bajar y borrar una: siempre con la versión que se vio (RemoteExt.ref). */
function useStoredOps(server: string, space: string) {
  const op = useOperation();
  const [doing, setDoing] = useState<Doing>("pull");
  const pull = (x: RemoteExt, to: { toTool: string; toAccount: string; replace: boolean; allowPlugin: boolean }) => {
    setDoing("pull");
    void op.run((b) => b.StartExtPull({ server, space, refs: [x.ref], fav: false, all: false, ...to }));
  };
  const remove = (x: RemoteExt) => {
    setDoing("remove");
    void op.run((b) => b.StartExtRemoteRemove({ server, space, refs: [x.ref] }));
  };
  return { op, doing, pull, remove };
}

function Stored({ server, space, exts }: { server: string; space: string; exts: RemoteExt[] }) {
  const { op, doing, pull, remove } = useStoredOps(server, space);
  const [filter, setFilter] = useState(NO_FILTER);
  const [viewing, setViewing] = useState<RemoteExt | null>(null);
  const [pulling, setPulling] = useState<RemoteExt | null>(null);
  const shown = exts.filter((x) => matchesExt(x, filter));
  return (
    <>
      <ExtFilters filter={filter} patch={(p) => setFilter((f) => ({ ...f, ...p }))} kinds={uniq<ExtKind>(exts.map((x) => x.kind))}
        tools={uniq(exts.map((x) => x.tool)).map((id) => ({ id, name: toolName(id) }))} />
      <SplitView empty="Pulsa «Ver» en una skill para leerla aquí.">
        {shown.length === 0 ? <EmptyState icon={<SearchX />} title="Ninguna coincide." action={<Button onClick={() => setFilter(NO_FILTER)}>Ver todas</Button>} /> : (
          <Card className="relative fill:min-h-24 fill:overflow-y-auto"><ul aria-label="Skills guardadas" className="divide-y divide-border">
            {shown.map((x) => <StoredSkillRow key={x.key} ext={x} busy={op.state.phase !== "idle"} onView={() => setViewing(x)} onPull={() => setPulling(x)} onRemove={() => remove(x)} />)}
          </ul></Card>
        )}
        {viewing && <RemoteExtViewer key={viewing.key} server={server} ext={viewing} onClose={() => setViewing(null)} />}
      </SplitView>
      {pulling && <PullDialog ext={pulling} onClose={() => setPulling(null)} onPull={(to) => { setPulling(null); pull(pulling, to); }} />}
      <OpDialog title={TITLE[doing]} op={op} errorHint={doing === "remove" ? REMOVE_HINT : undefined} />
    </>
  );
}

function ServerSkillsList({ place: { server, space, plain }, onNavigate }: { place: Destination; onNavigate: Navigate }) {
  const list = useRemoteExts(server, space);
  const push = <Button variant="primary" onClick={() => onNavigate({ screen: "send", what: "skills", via: "server", space })}><ArrowUpFromLine aria-hidden="true" /> Subir skills</Button>;
  const exts = list.data?.exts;
  const how = plain ? "sin cifrar" : "cifradas";
  const text = exts?.length ? `${countText(exts.length, "skill", "skills")} · ${formatSize(list.data!.size)} en ${space}, ${how}.` : `Van a ${space}, ${how}.`;
  return (
    <>
      <PanelBar text={text}><ReloadButton query={list} label="Volver a mirar" />{push}</PanelBar>
      <ErrorNote message={list.error} todo="comprueba en Estado que el servidor responde y pulsa «Volver a mirar»." />
      {list.loading && <div role="status" aria-label="Mirando el servidor…"><Skeleton className="h-40" /></div>}
      {exts?.length === 0 && (
        <EmptyState icon={<Puzzle />} title={`Aún no hay skills en ${space}.`} action={push}>Las subes desde aquí o desde Gestión y las bajas en cualquiera de tus equipos.</EmptyState>
      )}
      {exts && exts.length > 0 && <Stored server={server} space={space} exts={exts} />}
    </>
  );
}

/** Servidor → Skills: lo subido a un workspace, su estado frente a este equipo, y Ver, Bajar y Borrar. */
export function ServerSkills({ server, space, onNavigate }: ServerTabProps) {
  if (!server) return <NoOwnServer onNavigate={onNavigate}>Van a un workspace tuyo, no a los grupos.</NoOwnServer>;
  return (
    <InSpace key={server.name} server={server} space={space}>
      {(d) => <ServerSkillsList place={d} onNavigate={onNavigate} />}
    </InSpace>
  );
}
