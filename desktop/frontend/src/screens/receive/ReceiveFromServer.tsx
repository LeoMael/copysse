import { useState, type ReactNode } from "react";
import type { Server } from "../../bridge/serverTypes";
import { ChoiceRow } from "../../components/flow/ChoiceRow";
import { FlowGrid } from "../../components/flow/FlowGrid";
import { FlowSection } from "../../components/flow/FlowSection";
import { Skeleton } from "../../components/ui/skeleton";
import { lastUsedServer, personalServers } from "../../hooks/serverQueries";
import { ReceiveAccount } from "../receiveAccount/ReceiveAccount";
import { NoServer } from "../server/NoServer";
import { WHAT_ITEMS } from "../send/whatItems";
import type { ScreenProps, What } from "../types";
import { ReceiveChats } from "./chats/ReceiveChats";
import { ReceiveSkills } from "./skills/ReceiveSkills";
import type { ReceiveFlowProps } from "./types";

const FLOWS: Record<What, (props: ReceiveFlowProps) => ReactNode> = { chats: ReceiveChats, skills: ReceiveSkills, account: ReceiveAccount };

/** Traer → De mi servidor: qué (conversaciones, skills o la cuenta) y, debajo, lo que hay allí. */
export function ReceiveFromServer({ servers, ...props }: ScreenProps & { servers: Server[] | undefined }) {
  const [what, setWhat] = useState<What>(props.what ?? "chats");
  const [done, setDone] = useState(false);
  if (!servers) return <div role="status" aria-label="Cargando…"><Skeleton className="h-40" /></div>;
  if (servers.length === 0) return <NoServer onNavigate={props.onNavigate} />;
  const Flow = FLOWS[what];
  const server = personalServers(servers)?.find((s) => s.name === props.fromServer) ?? lastUsedServer(servers);
  return (
    <FlowGrid>
      {!done && (
        <FlowSection n={1} wide title="Qué" status="done" description="Lo que dejaste en el servidor desde otro equipo.">
          <ChoiceRow label="Qué traer" value={what} items={WHAT_ITEMS} onChange={setWhat} />
        </FlowSection>
      )}
      <Flow key={what} onDone={setDone} server={server} {...props} />
    </FlowGrid>
  );
}
