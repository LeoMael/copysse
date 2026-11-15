import { FileLock2, Send } from "lucide-react";
import { useRef, useState, type ReactNode } from "react";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { Page, PageHeader } from "../../components/shell/PageHeader";
import { ToolGate } from "../../components/ToolGate";
import { Button } from "../../components/ui/button";
import { Card, CardFooter } from "../../components/ui/card";
import { Skeleton } from "../../components/ui/skeleton";
import { useAuthExportPath, useTokenSetup } from "../../hooks/queries";
import { useOperation, type Operation } from "../../hooks/useOperation";
import type { Query } from "../../hooks/useQuery";
import type { TokenSetup } from "../../bridge/types";
import { useToolAccount, type ToolAccount } from "../../hooks/useToolAccount";
import { accountLabel } from "../../lib/accounts";
import { takeSecret } from "../../lib/secret";
import { SetupNotice } from "../setup/SetupNotice";
import type { Navigate, WizardProps } from "../types";
import { AccountPicker } from "./AccountPicker";
import { Destination } from "./Destination";
import { LoginElsewhere, MethodChoice } from "./MethodChoice";
import { KeySection } from "./KeySection";
import { SendAccountDone } from "./SendAccountDone";
import { EMPTY_SEND, exportMode, methodOf, type SendForm } from "./sendForm";

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-3 border-b border-border px-5 py-5 last:border-b-0" aria-label={title}>
      <h2 className="text-[13px] font-semibold text-muted-foreground">{title}</h2>
      {children}
    </section>
  );
}

function SshFailHint() {
  return (
    <>
      <p><strong>No se pudo enviar por SSH.</strong> Lo más probable:</p>
      <ul>
        <li>El otro equipo pide contraseña: esta app solo puede entrar con una clave SSH o un agente SSH.</li>
        <li>copysse no está instalado en el otro equipo.</li>
      </ul>
      <p>Arréglalo o despliega «Enviar directo por SSH» para volver al archivo cifrado.</p>
    </>
  );
}

function Key({ setup, ...rest }: { setup: Query<TokenSetup>; tool: string; account: string; who: string }) {
  if (setup.data) return <KeySection setup={setup.data} {...rest} />;
  if (setup.error) return <ErrorNote message={setup.error} todo="revisa el Diagnóstico y vuelve a intentarlo." />;
  return <Skeleton className="h-24" />;
}

/** El envío: archivo cifrado (frase de paso dos veces, deben coincidir) o SSH. La frase se borra al enviar. */
function useSubmit(ta: ToolAccount, form: SendForm, out: string, op: Operation) {
  const p1 = useRef<HTMLInputElement>(null);
  const p2 = useRef<HTMLInputElement>(null);
  const [mismatch, setMismatch] = useState(false);
  const submit = (mode: "token" | "creds") => {
    const [tool, account] = [ta.tool?.id ?? "", ta.account];
    if (form.via === "ssh") return void op.run((b) => b.StartAuthSend(tool, account, form.host.trim(), form.remote.trim(), mode));
    const a = takeSecret(p1);
    const b = takeSecret(p2);
    setMismatch(a !== b);
    if (a === b) void op.run((br) => br.StartAuthExport(tool, account, mode, out, a));
  };
  return { p1, p2, mismatch, submit };
}

function SendAccountForm({ ta, onNavigate }: { ta: ToolAccount; onNavigate: Navigate }) {
  const toolId = ta.tool?.id ?? "";
  const toolName = ta.tool?.name ?? toolId;
  const [form, setForm] = useState<SendForm>(EMPTY_SEND);
  const patch = (p: Partial<SendForm>) => setForm((f) => ({ ...f, ...p }));
  const modes = ta.tool?.authModes ?? [];
  const mode = exportMode(form, modes);
  const login = methodOf(form, modes) === "login";
  const setup = useTokenSetup(toolId, ta.account, mode === "token");
  const defOut = useAuthExportPath(toolId, ta.account, mode ?? "creds", mode !== null);
  const out = form.out ?? defOut.data ?? "";
  const op = useOperation();
  const s = useSubmit(ta, form, out, op);
  const home = () => onNavigate({ screen: "home" });
  if (op.state.phase === "done" && mode) return <SendAccountDone form={form} out={out} toolName={toolName} mode={mode} result={op.state} onHome={home} />;
  const acc = ta.accounts.find((a) => a.name === ta.account);
  const needsKey = mode === "token" && !setup.data?.hasToken;
  const ssh = form.via === "ssh";
  return (
    <>
      <Card>
        <Section title="Cuenta"><AccountPicker accounts={ta.accounts} value={ta.account} onChange={ta.setAccount} toolName={toolName} /></Section>
        <Section title="Cómo llevarla">
          <MethodChoice form={form} patch={patch} modes={modes} />
          {login && <LoginElsewhere toolName={toolName} />}
          {mode === "token" && <Key setup={setup} tool={toolId} account={ta.account} who={acc ? accountLabel(acc) : toolName} />}
        </Section>
        <form aria-label="Llevar la cuenta" onSubmit={(e) => { e.preventDefault(); if (mode) s.submit(mode); }}>
          {mode && (
            <Section title="Destino">
              <Destination form={form} patch={patch} out={out} p1={s.p1} p2={s.p2} />
              <ErrorNote message={s.mismatch ? "Las dos frases de paso no coinciden." : undefined} todo="escríbelas otra vez, iguales." />
            </Section>
          )}
          <CardFooter>
            {login
              ? <Button variant="primary" onClick={home}>Entendido</Button>
              : <Button type="submit" variant="primary" disabled={!mode || needsKey || op.state.phase !== "idle" || (ssh && !form.host.trim())}>
                  {ssh ? <><Send aria-hidden="true" /> Enviar por SSH</> : <><FileLock2 aria-hidden="true" /> Crear archivo</>}
                </Button>}
          </CardFooter>
        </form>
      </Card>
      <OpDialog title="Llevar mi cuenta" op={op} inlineDone errorHint={ssh ? <SshFailHint /> : undefined} />
    </>
  );
}

/** Llevar mi cuenta a otro equipo: una pantalla (cuenta, «Copiar mi sesión» elegido, destino, frase) y un botón. */
export function SendAccountScreen({ tool, account, onNavigate }: WizardProps) {
  const ta = useToolAccount("auth", { tool, account });
  return (
    <Page>
      <PageHeader title="Llevar mi cuenta a otro equipo" description="Para usar tu cuenta en otro PC sin complicaciones." />
      <div className="flex flex-col gap-4">
        <SetupNotice />
        <ToolGate ta={ta} cap="auth" what="llevar la cuenta a otro equipo" onTool={(id) => onNavigate({ screen: "sendAccount", tool: id })}>
          {ta.tool && ta.tool.authModes.length === 0
            ? <ErrorNote message={`${ta.tool.name} no permite llevar el inicio de sesión a otro equipo.`} />
            : <SendAccountForm key={ta.tool?.id} ta={ta} onNavigate={onNavigate} />}
        </ToolGate>
      </div>
    </Page>
  );
}
