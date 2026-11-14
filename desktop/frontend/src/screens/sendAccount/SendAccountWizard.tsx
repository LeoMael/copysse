import { useState } from "react";
import { useBridge } from "../../bridge/context";
import type { AuthExportMode, TokenSetup } from "../../bridge/types";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { ToolAccountPicker } from "../../components/ToolAccountPicker";
import { Wizard } from "../../components/wizard/Wizard";
import { useLoad } from "../../hooks/useLoad";
import { useOperation, type Operation } from "../../hooks/useOperation";
import { useToolAccount, type ToolAccount } from "../../hooks/useToolAccount";
import { accountLabel } from "../../lib/accounts";
import type { WizardProps } from "../types";
import { AccountChoice } from "./AccountChoice";
import { EMPTY_SEND, type SendForm } from "./sendForm";
import { SendAccountDone } from "./SendAccountDone";
import { StepKey } from "./StepKey";
import { StepMethod } from "./StepMethod";
import { StepTransport } from "./StepTransport";

type StepId = "account" | "method" | "key" | "transport" | "done";
const TITLES: Record<StepId, string> = { account: "Qué cuenta", method: "Cómo", key: "Crear la llave", transport: "Cómo llevarla", done: "Listo" };

interface Ctx {
  ta: ToolAccount;
  modes: AuthExportMode[];
  setup: TokenSetup | undefined;
  reloadSetup: () => void;
  form: SendForm;
  patch: (p: Partial<SendForm>) => void;
  mode: AuthExportMode;
  out: string;
  tokenOp: Operation;
  sendOp: Operation;
}

function whoOf(ta: ToolAccount): string {
  const acc = ta.accounts.find((a) => a.name === ta.account);
  return acc ? accountLabel(acc) : ta.tool?.id ?? "";
}

function StepBody({ id, c, onHome }: { id: StepId; c: Ctx; onHome: () => void }) {
  const tool = c.ta.tool?.id ?? "";
  const toolName = c.ta.tool?.name ?? tool;
  switch (id) {
    case "account":
      return (
        <div className="stack">
          <div className="toolbar"><ToolAccountPicker ta={c.ta} cap="auth" withAccount={false} /></div>
          <AccountChoice accounts={c.ta.accounts} value={c.ta.account} onChange={c.ta.setAccount} toolName={toolName} />
        </div>
      );
    case "method":
      return <StepMethod modes={c.modes} setup={c.setup} mode={c.mode} onMode={(mode) => c.patch({ mode })} toolName={toolName} />;
    case "key":
      return c.setup ? <StepKey setup={c.setup} tool={tool} account={c.ta.account} who={whoOf(c.ta)} op={c.tokenOp} onSaved={c.reloadSetup} /> : null;
    case "transport":
      return <StepTransport form={c.form} patch={c.patch} out={c.out} target={{ tool, account: c.ta.account, mode: c.mode }}
        op={c.sendOp} hasKey={c.setup?.hasToken ?? false} />;
    case "done":
      return <SendAccountDone form={c.form} out={c.out} toolName={toolName} result={c.sendOp.state} onHome={onHome} />;
  }
}

function SshFailHint() {
  return (
    <>
      <p><strong>No se pudo enviar por SSH.</strong> Lo más probable:</p>
      <ul>
        <li>El otro equipo pide contraseña: esta app solo puede entrar con una clave SSH o un agente SSH.</li>
        <li>copysse no está instalado en el otro equipo.</li>
      </ul>
      <p>Arréglalo o vuelve atrás y elige «Archivo cifrado».</p>
    </>
  );
}

/** Asistente A: llevar mi cuenta a otro equipo. */
export function SendAccountWizard({ tool, account, onNavigate }: WizardProps) {
  const bridge = useBridge();
  const ta = useToolAccount("auth", { tool, account });
  const toolId = ta.tool?.id ?? "";
  // Solo los modos que admite el adaptador; la llave (token) solo se prepara si la herramienta la tiene.
  const modes = ta.tool?.authModes ?? [];
  const withToken = modes.includes("token");
  const setup = useLoad(() => (toolId && withToken ? bridge.TokenSetupInfo(toolId, ta.account) : Promise.resolve(undefined)),
    `setup:${toolId}:${ta.account}:${withToken}`);
  const [form, setForm] = useState<SendForm>(EMPTY_SEND);
  const patch = (p: Partial<SendForm>) => setForm((f) => ({ ...f, ...p }));
  const mode: AuthExportMode = form.mode && modes.includes(form.mode) ? form.mode : (modes[0] ?? "creds");
  const defOut = useLoad(() => (toolId ? bridge.DefaultAuthExportPath(toolId, ta.account, mode) : Promise.resolve("")), `out:${toolId}:${ta.account}:${mode}`);
  const tokenOp = useOperation();
  const sendOp = useOperation();
  const [stepId, setStepId] = useState<StepId>("account");
  const done = sendOp.state.phase === "done";
  const id: StepId = done ? "done" : stepId;
  // Antes de salir del paso 2 se prevé; al salir queda fijado (si guardas la llave, el paso no desaparece).
  const needKey = id === "account" || id === "method" ? mode === "token" && !!setup.data && !setup.data.hasToken : form.keyStep;
  const ids: StepId[] = ["account", "method", ...(needKey ? (["key"] as const) : []), "transport", "done"];
  const steps = { back: () => setStepId(ids[Math.max(ids.indexOf(id) - 1, 0)] ?? "account"), go: setStepId };
  const ctx: Ctx = { ta, modes, setup: setup.data, reloadSetup: setup.reload, form, patch, mode, out: form.out ?? defOut.data ?? "", tokenOp, sendOp };
  const next = () => {
    if (id === "method") patch({ keyStep: needKey });
    steps.go(id === "account" ? "method" : id === "method" && needKey ? "key" : "transport");
  };
  const canNext = id === "account" ? !!toolId : id === "method" ? modes.length > 0 && (!withToken || !!setup.data) : id === "key" ? !!setup.data?.hasToken : false;

  return (
    <Wizard title="Llevar mi cuenta a otro equipo" steps={ids.map((s) => TITLES[s])} current={ids.indexOf(id)}
      onBack={id !== "account" && id !== "done" ? steps.back : undefined}
      onNext={id === "transport" || id === "done" ? undefined : next} nextDisabled={!canNext}>
      <ErrorNote message={ta.toolsError ?? setup.error} todo="revisa el Diagnóstico y vuelve a intentarlo." />
      <StepBody id={id} c={ctx} onHome={() => onNavigate({ screen: "home" })} />
      <OpDialog title="Guardar la llave" op={tokenOp} onClosed={setup.reload} />
      <OpDialog title="Llevar mi cuenta" op={sendOp} inlineDone errorHint={form.via === "ssh" ? <SshFailHint /> : undefined} />
    </Wizard>
  );
}
