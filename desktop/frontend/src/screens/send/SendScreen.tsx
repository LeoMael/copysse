import { useState, type ReactNode } from "react";
import type { Server } from "../../bridge/serverTypes";
import { ErrorNote } from "../../components/ErrorNote";
import { ChoiceRow } from "../../components/flow/ChoiceRow";
import { FlowGrid } from "../../components/flow/FlowGrid";
import { FlowSection } from "../../components/flow/FlowSection";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { WorkspacePicker } from "../../components/workspace/WorkspacePicker";
import { lastUsedServer, useServers } from "../../hooks/serverQueries";
import { useDestinations, type Destinations } from "../../hooks/useDestinations";
import { NoConsentNote } from "../server/chats/HubNotes";
import { SendAccount } from "../sendAccount/SendAccount";
import { SendChats } from "../sendChats/SendChats";
import type { Navigate, ScreenProps, Via, What } from "../types";
import { destFor, destItems } from "./destItems";
import { GroupActions } from "./GroupActions";
import { SendGroupContext } from "./sendPart";
import { SendResults } from "./SendResults";
import { SendSkills } from "./skills/SendSkills";
import type { SendFlowProps } from "./types";
import { useSendGroup } from "./useSendGroup";
import { useSendQueue } from "./useSendQueue";
import { toggleWhat, whatLabel } from "./whatItems";
import { WhatSection } from "./WhatSection";

const FLOWS: Record<What, (props: SendFlowProps) => ReactNode> = { chats: SendChats, skills: SendSkills, account: SendAccount };

interface WhereProps { whats: What[]; via: Via; servers: Server[]; dest: Destinations; onVia: (v: Via) => void; onNavigate: Navigate }

/** A dónde y, en tu servidor, dentro de qué workspace, grupo o suelto. */
function WhereSection({ whats, via, servers, dest, onVia, onNavigate }: WhereProps) {
  const items = destItems(whats, servers);
  const { current } = dest;
  return (
    <FlowSection n={2} title="A dónde" status="done" description="Siempre lo confirmas antes de que salga de este equipo.">
      <ChoiceRow label="A dónde llevarlo" value={via} items={items} onChange={onVia} />
      {items[0]?.disabled && <Button size="sm" variant="link" className="w-fit" onClick={() => onNavigate({ screen: "server", flow: "connect" })}>Conectar un servidor</Button>}
      {via === "server" && <WorkspacePicker dest={dest} />}
      {via === "server" && dest.teamsError && <ErrorNote message={`No se pudieron mirar tus grupos: ${dest.teamsError}`} todo="revisa el grupo en Servidor → Grupos." />}
      {via === "server" && whats.length > 1 && <p className="text-[0.8125rem] text-muted-foreground">Para subir a un grupo o algo suelto, lleva una sola cosa.</p>}
      {via === "server" && current && !current.consent && <NoConsentNote team={current.team} onGo={() => onNavigate({ screen: "server", tab: "groups" })} />}
    </FlowSection>
  );
}

interface PartProps { what: What; grouped: boolean; hidden: boolean; flow: SendFlowProps }

/** Los apartados de una cosa. Con otras, bajo su nombre; ocultos (no desmontados) mientras se ve el resultado, para volver a ellos. */
function Part({ what, grouped, hidden, flow }: PartProps) {
  const Flow = FLOWS[what];
  return (
    <FlowGrid role={grouped ? "group" : undefined} aria-label={grouped ? whatLabel(what) : undefined} className={hidden ? "hidden" : "flow-grid"}>
      {grouped && <h2 className="mt-3 text-base font-semibold leading-6 tracking-[-0.01em]">{whatLabel(what)}</h2>}
      <Flow {...flow} />
    </FlowGrid>
  );
}

/** Los apartados: qué y a dónde y, debajo, lo que pida cada cosa marcada; con varias, un solo botón y un resumen común. */
function SendForm({ servers, what, via: initialVia, tool, account, chats, exts, team, space, onNavigate }: ScreenProps & { servers: Server[] }) {
  const [whats, setWhats] = useState<What[]>([what ?? "chats"]);
  const [wanted, setVia] = useState<Via | undefined>(initialVia);
  const [done, setDone] = useState(false);
  const { group, infos, startOf } = useSendGroup(whats);
  const queue = useSendQueue(startOf, (w) => infos[w]?.out ?? "");
  const via = destFor(whats, wanted, servers);
  const server = lastUsedServer(servers);
  const grouped = whats.length > 1;
  // Una cuenta o una skill nunca van a un grupo; varias cosas a la vez, siempre a un workspace.
  const dest = useDestinations(server, { team, space, teams: !grouped && whats[0] === "chats", loose: !grouped, enabled: via === "server" });
  const finished = queue.results !== null;
  const flow: SendFlowProps = { onDone: setDone, via, onVia: setVia, server, dest, tool, account, chats, exts, onNavigate };
  const summaries = grouped ? Object.fromEntries(whats.map((w) => [w, infos[w]?.summary])) : {};
  return (
    <FlowGrid>
      {queue.results && <SendResults results={queue.results} via={via} server={server?.name ?? ""} onHome={() => onNavigate({ screen: "home" })}
        onRetry={(left) => { setWhats(left); queue.clear(); }} />}
      {!done && !finished && (
        <>
          <WhatSection whats={whats} onToggle={(w) => setWhats((cur) => toggleWhat(cur, w))} summaries={summaries} />
          {whats.length > 0 && <WhereSection whats={whats} via={via} servers={servers} dest={dest} onVia={setVia} onNavigate={onNavigate} />}
        </>
      )}
      <SendGroupContext value={grouped ? group : null}>
        {whats.map((w) => <Part key={w} what={w} grouped={grouped} hidden={finished} flow={flow} />)}
      </SendGroupContext>
      {grouped && !finished && <GroupActions whats={whats} infos={infos} via={via} server={server?.name ?? ""} queue={queue} />}
    </FlowGrid>
  );
}

/** Llevar: qué (conversaciones, skills, la cuenta o varias a la vez) y a dónde (tu servidor, un archivo u otro equipo). */
export function SendScreen(props: ScreenProps) {
  const servers = useServers();
  return (
    <Page size="form">
      <PageHeader title="Llevar" description="Marca qué y a dónde: a tu servidor, a un archivo o a otro equipo." />
      {servers.loading
        ? <div role="status" aria-label="Cargando…" className="flex flex-col gap-3"><Skeleton className="h-32" /><Skeleton className="h-40" /></div>
        : <SendForm servers={servers.data ?? []} {...props} />}
    </Page>
  );
}
