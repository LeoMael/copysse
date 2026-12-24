import { ArrowUpFromLine } from "lucide-react";
import { useContext } from "react";
import { FlowStack } from "../../components/flow/FlowGrid";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import { useDone } from "../../components/flow/useDone";
import { OpDialog } from "../../components/op/OpDialog";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { destMissing, destText, type Destination } from "../../lib/destinations";
import { conversationsText } from "../../lib/format";
import { toolName } from "../../lib/tools";
import { LooseSection } from "../send/LooseSection";
import { readersText } from "../send/placeText";
import { SendGroupContext, useSendPart } from "../send/sendPart";
import { FIRST_STEP, type SendFlowProps } from "../send/types";
import { LOOSE_REQ, useLoose } from "../send/useLoose";
import { HubFailure } from "../server/chats/HubFailure";
import { ExperimentalNote } from "../server/chats/HubNotes";
import { TeamPushDialog } from "../server/chats/TeamPushDialog";
import { useServerChatsOps } from "../server/chats/useServerChatsOps";
import { chosenText, PICK_ONE } from "./chatsForm";
import { ChatsHint } from "./ChatsHint";
import { PickSection } from "./PickSection";
import { SendChatsAside } from "./SendChatsAside";
import { PushDone } from "./PushDone";
import type { SendChatsState } from "./useSendChats";

type Props = SendFlowProps & { choice: AccountChoice; s: SendChatsState };

function PushForm({ current, choice, s, onDone, chats, onNavigate }: Props & { current: Destination }) {
  const tool = choice.tool!;
  const name = toolName(tool.id, tool.name);
  const ops = useServerChatsOps(current, tool.id, choice.account);
  const loose = useLoose();
  const single = current.kind === "loose";
  const n = s.chosen.length;
  const to = current.team ? `al grupo ${current.team}` : `a ${current.server}`;
  const missing = destMissing(current) || (single ? loose.missing : "");
  const push = () => {
    const ids = s.chosen.map((c) => c.id);
    if (!single) return ops.push(ids);
    const taken = loose.take(n);
    if (taken) ops.pushLoose({ ...LOOSE_REQ, server: current.server, kind: "chat", tool: tool.id, account: choice.account, ids, ...taken.how }, taken.secret);
  };
  useDone(ops.op.state.phase === "done", onDone);
  if (ops.op.state.phase === "done") {
    const at = single ? { tab: "spaces" as const } : { tab: "chats" as const, ...(current.team ? { team: current.team } : { space: current.space }) };
    return <PushDone count={n} to={to} loose={single} description={readersText(current, loose.plain)} result={ops.op.state.result} onSee={() => onNavigate({ screen: "server", ...at })}
      onHome={() => onNavigate({ screen: "home" })} />;
  }
  return (
    <>
      <PickSection n={FIRST_STEP} choice={choice} s={s} folded={Boolean(chats?.length)} />
      {single && <LooseSection n={FIRST_STEP + 1} s={loose} count={n} server={current.server} />}
      <FlowStack>
        {tool.experimental && <ExperimentalNote toolName={name} />}
        <HubFailure failed={ops.failed} />
      </FlowStack>
      <ActionBar hint={n > 0 && missing ? missing : <ChatsHint s={s} />}>
        <Button variant="primary" disabled={n === 0 || destMissing(current) !== "" || ops.op.state.phase !== "idle"} onClick={push}>
          <ArrowUpFromLine aria-hidden="true" /> {n > 0 ? `Subir ${conversationsText(n)} ${to}` : `Subir ${to}`}
        </Button>
      </ActionBar>
      <SendChatsAside choice={choice} s={s} where={destText(current)} />
      {ops.sharing && <TeamPushDialog req={ops.sharing} toolName={name} onShare={ops.share} onCancel={ops.closeShare} />}
      <OpDialog title={`Subir ${to}`} op={ops.op} inlineDone onClosed={ops.closed} />
    </>
  );
}

/** Con otras cosas: solo cuáles; van al mismo workspace que lo demás. */
function GroupedPick({ dest, choice, s, chats }: Props) {
  const { current } = dest;
  const { from } = useSendPart("chats", {
    summary: chosenText(s.chosen), missing: s.chosen.length === 0 ? PICK_ONE : destMissing(current), steps: 1, out: "",
    start: () => (current && !destMissing(current) ? (b) => b.StartPush({ server: current.server, team: "", space: current.space, tool: choice.tool!.id, account: choice.account,
      ids: s.chosen.map((c) => c.id), withMemory: false }) : null),
  });
  return (
    <>
      <PickSection n={from} choice={choice} s={s} folded={Boolean(chats?.length)} />
      {choice.tool!.experimental && <ExperimentalNote toolName={toolName(choice.tool!.id, choice.tool!.name)} />}
    </>
  );
}

/** Conversaciones a un workspace, a un grupo o sueltas (se elige en «A dónde»). En un grupo, antes se ve lo que verá. */
export function SendChatsServer(props: Props) {
  const grouped = useContext(SendGroupContext) !== null;
  const { current } = props.dest;
  if (grouped) return <GroupedPick {...props} />;
  // Mientras no se sabe dónde, ya se puede elegir cuáles.
  if (!current) return <PickSection n={FIRST_STEP} choice={props.choice} s={props.s} folded={Boolean(props.chats?.length)} />;
  return <PushForm {...props} current={current} />;
}
