import { Plug } from "lucide-react";
import { useId } from "react";
import { FlowGrid } from "../../../components/flow/FlowGrid";
import { WizardAside } from "../../../components/flow/WizardAside";
import { OpDialog } from "../../../components/op/OpDialog";
import { ActionBar } from "../../../components/shell/ActionBar";
import { Page } from "../../../components/shell/Page";
import { PageHeader } from "../../../components/shell/PageHeader";
import { Button } from "../../../components/ui/button";
import type { Navigate } from "../../types";
import { ConnectAuth } from "./ConnectAuth";
import { ConnectDone } from "./ConnectDone";
import { ConnectName } from "./ConnectName";
import { ConnectWhere } from "./ConnectWhere";
import { useConnect, type ConnectState } from "./useConnect";

const NEXT = ["Si es la primera vez, ves la huella del servidor y dices si es el tuyo.", "copysse entra por ssh. No instala ni cambia nada allí.", "Ves qué hay y eliges o creas un workspace."];

const FAIL_HINT = (
  <ul>
    <li>Si no pudo autenticarse: prueba «Con contraseña» o elige otra llave.</li>
    <li>Si no responde: comprueba el equipo, el puerto y que el servidor está encendido.</li>
    <li>Si dice que la huella cambió, no sigas hasta saber por qué: puede no ser tu servidor.</li>
  </ul>
);

function ConnectForm({ s, onCancel, onSetup }: { s: ConnectState; onCancel: () => void; onSetup: () => void }) {
  const formId = useId();
  const { op, form } = s;
  return (
    <>
      <form id={formId} aria-label="Conectar un servidor" onSubmit={(e) => { e.preventDefault(); s.submit(); }}>
        <FlowGrid>
          <ConnectWhere n={1} s={s} />
          <ConnectAuth n={2} s={s} />
          <ConnectName n={3} s={s} />
        </FlowGrid>
      </form>
      <p className="mt-4 text-[0.8125rem] text-muted-foreground">
        ¿Vas a dejar a un agente trabajando allí? Es más seguro con un usuario solo para copysse.{" "}
        <Button size="sm" variant="link" className="h-auto px-0" onClick={onSetup}>Preparar un usuario dedicado</Button> (avanzado: necesita administrador).
      </p>
      <ActionBar hint={s.missing || `Se entra en ${s.target} y se guarda como «${s.name}».`}>
        <Button onClick={onCancel}>Cancelar</Button>
        <Button type="submit" form={formId} variant="primary" disabled={s.missing !== "" || op.state.phase !== "idle"}><Plug aria-hidden="true" /> Conectar</Button>
      </ActionBar>
      <WizardAside next={NEXT} items={[
        { label: "Servidor", value: s.target || null },
        { label: "Cómo entras", value: form.how === "password" ? "Con contraseña (no se guarda)" : "Con una llave" },
        { label: "Nombre en copysse", value: s.name || null },
      ]} />
      <OpDialog title="Conectar un servidor" op={op} inlineDone errorHint={FAIL_HINT} />
    </>
  );
}

/** Conectar un servidor: dónde, cómo se entra y su nombre. No instala nada ni pide ninguna frase de copysse. */
export function ConnectScreen({ onNavigate }: { onNavigate: Navigate }) {
  const s = useConnect();
  const home = () => onNavigate({ screen: "server" });
  return (
    <Page size="form">
      <PageHeader title="Conectar un servidor" back={{ label: "Servidor", run: home }}
        description="Con el mismo usuario y la misma llave o contraseña que usarías con ssh. copysse no tiene nube: solo habla con tu servidor." />
      {s.op.state.phase === "done"
        ? <ConnectDone name={s.name} target={s.target} withPassword={s.form.how === "password"} result={s.op.state.result} onSee={home} />
        : <ConnectForm s={s} onCancel={home} onSetup={() => onNavigate({ screen: "server", flow: "setup" })} />}
    </Page>
  );
}
