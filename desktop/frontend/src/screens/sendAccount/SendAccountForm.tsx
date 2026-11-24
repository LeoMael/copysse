import { useId } from "react";
import { AccountPicker } from "../../components/account/AccountPicker";
import { FlowSection } from "../../components/flow/FlowSection";
import { passphraseOk } from "../../components/flow/passphrase";
import { OpDialog } from "../../components/op/OpDialog";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import { accountLabel } from "../../lib/accounts";
import { toolName } from "../../lib/tools";
import type { Navigate } from "../types";
import { DestinationSection } from "./DestinationSection";
import { KeyStep } from "./KeyStep";
import { LoginElsewhere } from "./LoginElsewhere";
import { MethodSection } from "./MethodSection";
import { SendAccountAside } from "./SendAccountAside";
import { SendAccountDone } from "./SendAccountDone";
import { SendActions } from "./SendActions";
import { sendHint } from "./sendHint";
import { SshFailHint } from "./SshFailHint";
import { useSendAccount } from "./useSendAccount";

/**
 * «Llevar mi cuenta» en apartados numerados: 1 Cuenta, 2 Cómo (plegado con su resumen), 3 la llave (solo
 * con «Llave de acceso») y el destino. Lo que aún no toca sale en gris; el botón dice lo que hará.
 */
export function SendAccountForm({ choice, onNavigate }: { choice: AccountChoice; onNavigate: Navigate }) {
  const s = useSendAccount(choice);
  const formId = useId();
  const { tool, form, mode, op, send } = s;
  const name = toolName(tool.id, tool.name);
  const home = () => onNavigate({ screen: "home" });
  if (op.state.phase === "done" && mode) return <SendAccountDone form={form} out={s.out} toolName={name} mode={mode} result={op.state} onHome={home} />;
  const ssh = form.via === "ssh";
  const login = s.method === "login";
  const destN = mode === "token" ? 4 : 3;
  const ready = ssh ? form.host.trim() !== "" : passphraseOk(send.pass);
  const who = choice.selected ? accountLabel(choice.selected) : name;
  return (
    <>
      <div className="flex flex-col gap-3">
        <FlowSection n={1} title="Cuenta" status="done" description="La que quieres usar en el otro equipo.">
          <AccountPicker groups={choice.groups} value={choice.value} onChange={s.pickAccount} hideLabel />
        </FlowSection>
        <MethodSection n={2} method={s.method} onChange={(method) => s.patch({ method })} modes={tool.authModes} />
        {login && <LoginElsewhere n={3} toolName={name} />}
        {mode === "token" && <KeyStep key={`${tool.id}:${choice.account}`} n={3} setup={s.setup} tool={tool.id} account={choice.account} who={who} />}
        {mode && (
          <DestinationSection n={destN} status={s.needsKey ? "pending" : ready ? "done" : "active"} form={form} patch={s.patch} out={s.out}
            p1={send.p1} p2={send.p2} onPassphrase={send.onPassphrase} error={send.error} formId={formId} onSubmit={() => send.submit(mode)} />
        )}
      </div>
      <SendActions hint={sendHint({ login, needsKey: s.needsKey, ssh, host: form.host, pass: send.pass })} login={login} ssh={ssh}
        disabled={s.needsKey || op.state.phase !== "idle" || (ssh && !form.host.trim())} formId={formId} onHome={home} />
      <SendAccountAside choice={choice} s={s} />
      <OpDialog title="Llevar mi cuenta" op={op} inlineDone errorHint={ssh ? <SshFailHint /> : undefined} />
    </>
  );
}
