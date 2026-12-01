import { MessagesSquare } from "lucide-react";
import type { StoredSpace } from "../../../bridge/contentTypes";
import { EmptyState } from "../../../components/EmptyState";
import { ErrorNote } from "../../../components/ErrorNote";
import { useDone } from "../../../components/flow/useDone";
import { FlowSection } from "../../../components/flow/FlowSection";
import { OpDialog } from "../../../components/op/OpDialog";
import { Button } from "../../../components/ui/button";
import { useTools } from "../../../hooks/queries";
import { useServerContent } from "../../../hooks/serverQueries";
import { useOperation } from "../../../hooks/useOperation";
import { conversationsText } from "../../../lib/format";
import { canPull } from "../../../lib/hubChats";
import { toolNameIn } from "../../../lib/tools";
import { ReceiveChatsDone } from "../../receiveChats/ReceiveChatsDone";
import { ChatsSkeleton } from "../../server/chats/ChatsSkeleton";
import { StoredChatRow } from "../../server/chats/StoredChatRow";
import { ReceiveAside } from "../ReceiveAside";
import type { ReceiveFlowProps } from "../types";

interface SpaceProps {
  space: StoredSpace;
  busy: boolean;
  onPull: (id: string) => void;
}

/** Un espacio que no se pudo leer: en un grupo (p. ej., aún sin unirse) no es un fallo de lo tuyo y se dice en bajo. */
function SpaceError({ space: { team, error } }: { space: StoredSpace }) {
  if (!error) return null;
  if (team) return <p className="text-[0.8125rem] text-muted-foreground">No se pudo leer: {error}. Mira Servidor → Grupos.</p>;
  return <ErrorNote message={`No se pudo leer: ${error}`} todo="comprueba en Servidor → Estado que responde." />;
}

/** Lo que se puede traer de un espacio (el tuyo o un grupo); lo que ya está al día solo se cuenta. */
function Space({ space, busy, onPull }: SpaceProps) {
  const tools = useTools().data;
  const name = space.team ? `Grupo ${space.team}` : "Tu espacio personal";
  const pullable = space.chats.filter(canPull);
  const rest = space.chats.length - pullable.length;
  return (
    <section aria-label={name} className="flex flex-col gap-2">
      <h3 className="text-[0.8125rem] font-semibold">{name}
        {rest > 0 && <span className="font-normal text-muted-foreground"> · {conversationsText(rest)} más, ya al día aquí</span>}</h3>
      <SpaceError space={space} />
      {!space.error && pullable.length === 0 && <p className="text-[0.8125rem] text-muted-foreground">No hay nada nuevo que traer.</p>}
      {pullable.length > 0 && (
        <ul aria-label={`Para traer de ${name}`} className="divide-y divide-border rounded-lg border border-border">
          {pullable.map((c) => <StoredChatRow key={`${c.tool}/${c.id}`} chat={c} toolName={toolNameIn(tools, c.tool)} busy={busy} onPull={() => onPull(c.id)} />)}
        </ul>
      )}
    </section>
  );
}

/** Traer → De mi servidor → Conversaciones: lo que allí es más nuevo o no está aquí, de tu espacio y de tus grupos. */
export function ReceiveChats({ onDone, server, onNavigate }: ReceiveFlowProps) {
  const content = useServerContent(server?.name ?? "");
  const op = useOperation();
  useDone(op.state.phase === "done", onDone);
  if (op.state.phase === "done") {
    return <ReceiveChatsDone state={op.state} dryRun={false} onHome={{ label: "Volver a la lista", run: op.reset }} onReal={op.reset} />;
  }
  const pull = ({ server: from, team, chats }: StoredSpace, id: string) => {
    const c = chats.find((x) => x.id === id)!;
    void op.run((b) => b.StartPull({ server: from, team, tool: c.tool, account: c.localAccount, ids: [id], cwd: "" }));
  };
  return (
    <>
      <FlowSection n={2} wide title="Cuáles" status="active" description="Las que no están en este equipo o allí son más nuevas.">
        <ErrorNote message={content.error} todo="comprueba en Servidor → Estado que responde." />
        {content.loading && <ChatsSkeleton />}
        {content.data?.spaces.length === 0 && <EmptyState bare icon={<MessagesSquare />} title="Aún no hay nada guardado allí." />}
        {content.data?.spaces.map((s) => <Space key={`${s.server}/${s.team}`} space={s} busy={op.state.phase !== "idle"} onPull={(id) => pull(s, id)} />)}
        <Button size="sm" variant="link" className="w-fit px-0" onClick={() => onNavigate({ screen: "server", tab: "chats" })}>Ver todo lo guardado en el servidor</Button>
      </FlowSection>
      <ReceiveAside server={server?.name ?? null} what="Conversaciones" />
      <OpDialog title="Traer del servidor" op={op} inlineDone />
    </>
  );
}
