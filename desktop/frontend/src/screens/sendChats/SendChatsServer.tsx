import { ArrowUpFromLine } from "lucide-react";
import { useContext } from "react";
import { FlowStack } from "../../components/flow/FlowGrid";
import { Skeleton } from "../../components/ui/skeleton";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import { FlowSection } from "../../components/flow/FlowSection";
import { useDone } from "../../components/flow/useDone";
import { OpDialog } from "../../components/op/OpDialog";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import type { Destination } from "../../lib/destinations";
import { conversationsText } from "../../lib/format";
import { toolName } from "../../lib/tools";
import { SendGroupContext, useSendPart } from "../send/sendPart";
import { FIRST_STEP, type SendFlowProps } from "../send/types";
import { DestinationPicker } from "../server/chats/DestinationPicker";
import { HubFailure } from "../server/chats/HubFailure";
import { ExperimentalNote, NoConsentNote } from "../server/chats/HubNotes";
import { TeamPushDialog } from "../server/chats/TeamPushDialog";
import { useDestinations, type Destinations } from "../server/chats/useDestinations";
import { useServerChatsOps } from "../server/chats/useServerChatsOps";
import { chosenText, PICK_ONE } from "./chatsForm";
import { ChatsHint } from "./ChatsHint";
import { PickSection } from "./PickSection";
import { SendChatsAside } from "./SendChatsAside";
import { PushDone } from "./PushDone";
import type { SendChatsState } from "./useSendChats";

type Props = SendFlowProps & { choice: AccountChoice; s: SendChatsState };

/** Dónde dentro del servidor (tu espacio o un grupo) y lo que hay que saber antes de subir ahí. */
function WhereSection({ dest, current, onGroups }: { dest: Destinations; current: Destination; onGroups: () => void }) {
  if (dest.list.length < 2 && current.consent) return null;
  return (
    <FlowSection n={FIRST_STEP + 1} title="En qué espacio" status={current.consent ? "done" : "active"}
      description="En el tuyo solo lo lees tú; en un grupo, todas sus personas.">
      <DestinationPicker dest={dest} />
      {!current.consent && <NoConsentNote team={current.team} onGo={onGroups} />}
    </FlowSection>
  );
}

function PushForm({ dest, current, choice, s, onDone, chats, onNavigate }: Props & { dest: Destinations; current: Destination }) {
  const tool = choice.tool!;
  const name = toolName(tool.id, tool.name);
  const ops = useServerChatsOps(current, tool.id, choice.account);
  const where = current.team ? `el grupo ${current.team}` : current.server;
  const n = s.chosen.length;
  const to = current.team ? `al grupo ${current.team}` : `a ${current.server}`;
  useDone(ops.op.state.phase === "done", onDone);
  if (ops.op.state.phase === "done") {
    return <PushDone count={n} to={to} result={ops.op.state.result} onSee={() => onNavigate({ screen: "server", tab: "chats", ...(current.team ? { team: current.team } : {}) })}
      onHome={() => onNavigate({ screen: "home" })} />;
  }
  return (
    <>
      <PickSection n={FIRST_STEP} choice={choice} s={s} folded={Boolean(chats?.length)} />
      <FlowStack>
        {tool.experimental && <ExperimentalNote toolName={name} />}
        <WhereSection dest={dest} current={current} onGroups={() => onNavigate({ screen: "server", tab: "groups" })} />
        <HubFailure failed={ops.failed} />
      </FlowStack>
      <ActionBar hint={<ChatsHint s={s} />}>
        <Button variant="primary" disabled={n === 0 || !current.consent || ops.op.state.phase !== "idle"} onClick={() => ops.push(s.chosen.map((c) => c.id))}>
          <ArrowUpFromLine aria-hidden="true" /> {n > 0 ? `Subir ${conversationsText(n)} ${to}` : `Subir ${to}`}
        </Button>
      </ActionBar>
      <SendChatsAside choice={choice} s={s} where={where} />
      {ops.sharing && <TeamPushDialog req={ops.sharing} toolName={name} onShare={ops.share} onCancel={ops.closeShare} />}
      <OpDialog title={`Subir ${to}`} op={ops.op} inlineDone onClosed={ops.closed} />
    </>
  );
}

/** Con otras cosas: solo cuáles, y a tu espacio (subir a un grupo pide antes ver lo que verá). */
function GroupedPick({ dest, to, choice, s, chats }: Props & { dest: Destinations; to: string }) {
  const { from } = useSendPart("chats", {
    summary: chosenText(s.chosen), missing: s.chosen.length === 0 ? PICK_ONE : "", steps: 1, out: "",
    start: () => (b) => b.StartPush({ server: to, team: "", tool: choice.tool!.id, account: choice.account, ids: s.chosen.map((c) => c.id), withMemory: false }),
  });
  return (
    <>
      <PickSection n={from} choice={choice} s={s} folded={Boolean(chats?.length)} />
      {choice.tool!.experimental && <ExperimentalNote toolName={toolName(choice.tool!.id, choice.tool!.name)} />}
      {dest.list.some((d) => d.team) && <p className="text-[0.8125rem] text-muted-foreground">Van a tu espacio personal. Para subirlas a un grupo, llévalas solas.</p>}
    </>
  );
}

/** Conversaciones a tu servidor (o a un grupo): cuáles y en qué espacio. En un grupo, antes se ve lo que verá. */
export function SendChatsServer(props: Props) {
  const grouped = useContext(SendGroupContext) !== null;
  const dest = useDestinations(props.server, props.team);
  if (grouped && props.server) return <GroupedPick {...props} dest={dest} to={props.server.name} />;
  if (!dest.current) return dest.loading && <div role="status" aria-label="Cargando…"><Skeleton className="h-40" /></div>;
  return <PushForm {...props} dest={dest} current={dest.current} />;
}
