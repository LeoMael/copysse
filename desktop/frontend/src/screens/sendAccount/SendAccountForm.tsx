import { useId } from "react";
import { AccountPicker } from "../../components/account/AccountPicker";
import { FlowGrid } from "../../components/flow/FlowGrid";
import { FlowSection } from "../../components/flow/FlowSection";
import { useDone } from "../../components/flow/useDone";
import { OpDialog } from "../../components/op/OpDialog";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { accountLabel } from "../../lib/accounts";
import { destMissing } from "../../lib/destinations";
import { toolName } from "../../lib/tools";
import { useSendPart } from "../send/sendPart";
import type { SendFlowProps } from "../send/types";
import { DestinationSection } from "./DestinationSection";
import { KeyStep } from "./KeyStep";
import { LoginElsewhere } from "./LoginElsewhere";
import { MethodSection } from "./MethodSection";
import { SendAccountAside } from "./SendAccountAside";
import { SendAccountDone } from "./SendAccountDone";
import { SendActions } from "./SendActions";
import { METHOD_NAME } from "./sendForm";
import { sendHint, sendMissing } from "./sendHint";
import { SshFailHint } from "./SshFailHint";
import { useSendAccount } from "./useSendAccount";

/**
 * La cuenta en apartados numerados, tras «Qué» y «A dónde»: Cuenta, Cómo (plegado con su resumen), la llave (solo con
 * «Llave de acceso») y lo del destino. Lo que aún no toca sale en gris; el botón dice lo que hará. Con otras cosas, solo
 * sus apartados (el botón es el de todas).
 */
export function SendAccountForm({ choice, onDone, via, onVia, dest, onNavigate }: SendFlowProps & { choice: AccountChoice }) {
  const s = useSendAccount(choice, via, dest.current);
  const formId = useId();
  useDone(s.op.state.phase === "done", onDone);
  const { tool, form, mode, op, send } = s;
  const name = toolName(tool.id, tool.name);
  const login = s.method === "login";
  const who = choice.selected ? accountLabel(choice.selected) : name;
  const hints = { login, needsKey: s.needsKey, via, host: form.host, asks: send.asks, pass: send.pass, place: s.place };
  const ownSteps = mode === "token" ? 4 : 3;
  const { grouped, from: n } = useSendPart("account", { summary: `${who} · ${METHOD_NAME[s.method]}`, missing: sendMissing(hints), steps: ownSteps,
    out: via === "file" ? s.out : "", start: () => (mode ? send.take(mode) : null) });
  const home = () => onNavigate({ screen: "home" });
  if (op.state.phase === "done" && mode) {
    return <SendAccountDone form={form} via={via} out={s.out} toolName={name} mode={mode} place={s.place} asked={send.asks} result={op.state} onHome={home} />;
  }
  const ssh = via === "ssh";
  const destN = n + ownSteps - 1;
  const ready = ssh ? form.host.trim() !== "" : send.phraseOk;
  return (
    <>
      <FlowGrid>
        <FlowSection n={n} title="Cuenta" status="done" description="La que quieres usar en el otro equipo.">
          <AccountPicker groups={choice.groups} value={choice.value} onChange={s.pickAccount} hideLabel />
        </FlowSection>
        <MethodSection n={n + 1} method={s.method} onChange={(method) => s.patch({ method })} modes={tool.authModes} />
        {login && <LoginElsewhere n={n + 2} toolName={name} />}
        {mode === "token" && <KeyStep key={`${tool.id}:${choice.account}`} n={n + 2} setup={s.setup} tool={tool.id} account={choice.account} who={who} />}
        {mode && (
          <DestinationSection n={destN} status={s.needsKey ? "pending" : ready ? "done" : "active"} s={s} via={via} onVia={onVia} mode={mode}
            formId={formId} onSubmit={() => { if (!grouped) send.submit(mode); }} />
        )}
      </FlowGrid>
      {!grouped && (
        <>
          <SendActions hint={sendHint(hints)} login={login} via={via}
            disabled={s.needsKey || op.state.phase !== "idle" || (ssh && !form.host.trim()) || (via === "server" && destMissing(s.place) !== "")} formId={formId} onHome={home} />
          <SendAccountAside choice={choice} s={s} via={via} />
          <OpDialog title="Llevar mi cuenta" op={op} inlineDone errorHint={ssh ? <SshFailHint /> : undefined} />
        </>
      )}
    </>
  );
}
