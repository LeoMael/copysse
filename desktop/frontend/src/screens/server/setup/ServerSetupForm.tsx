import { Server } from "lucide-react";
import { useId } from "react";
import { ErrorNote } from "../../../components/ErrorNote";
import { FlowGrid } from "../../../components/flow/FlowGrid";
import { FlowSection } from "../../../components/flow/FlowSection";
import { passphraseOk, passphraseProblem } from "../../../components/flow/passphrase";
import { PassphrasePair } from "../../../components/flow/PassphrasePair";
import { OpDialog } from "../../../components/op/OpDialog";
import { ActionBar } from "../../../components/shell/ActionBar";
import { Button } from "../../../components/ui/button";
import type { Navigate } from "../../types";
import { ServerSetupAside } from "./ServerSetupAside";
import { ServerSetupDone } from "./ServerSetupDone";
import { SetupExplainer } from "./SetupExplainer";
import { SetupFailHint } from "./SetupFailHint";
import { SetupUserSection } from "./SetupUserSection";
import { SetupWhereSection } from "./SetupWhereSection";
import { useServerSetup, type ServerSetupState } from "./useServerSetup";

interface Props {
  onCancel: () => void;
  /** Terminado: ver el servidor. */
  onDone: () => void;
  onNavigate: Navigate;
}

const SPACE_NOTE = "Cifra lo que guardas en el servidor: él no puede leerlo. Si ya preparaste este servidor desde otro equipo, escribe la misma. "
  + "copysse no la guarda: la necesitarás en cada equipo nuevo.";

function hintOf(s: ServerSetupState): string {
  if (!s.targetOk) return "Escribe dónde está tu servidor.";
  const problem = passphraseProblem(s.phrase.pass, "frase de tu espacio");
  if (problem) return problem;
  return s.form.existing ? "Se comprueba que tu usuario entra y se crea o abre tu espacio." : "Antes de tocar nada verás la orden y la confirmarás.";
}

/**
 * «Preparar mi servidor» en apartados numerados: con qué usuario (uno que ya tienes o el dedicado de copysse), dónde
 * está, qué hará copysse y la frase del espacio dos veces. Un botón que dice lo que hace.
 */
export function ServerSetupForm({ onCancel, onDone, onNavigate }: Props) {
  const s = useServerSetup();
  const formId = useId();
  const { op, phrase, form } = s;
  if (op.state.phase === "done") return <ServerSetupDone login={s.login} existing={form.existing} name={s.name} result={op.state.result} onDone={onDone} onNavigate={onNavigate} />;
  const busy = op.state.phase === "starting" || op.state.phase === "running";
  return (
    <>
      <FlowGrid>
        <SetupUserSection n={1} s={s} />
        <SetupWhereSection n={2} s={s} />
        <SetupExplainer n={3} login={s.login} existing={form.existing} />
        <FlowSection n={4} title="Frase de tu espacio" status={passphraseOk(phrase.pass) ? "done" : "active"}
          description="Tu espacio es la parte del servidor que es solo tuya.">
          <form id={formId} aria-label="Preparar mi servidor" className="flex flex-col gap-3" onSubmit={(e) => { e.preventDefault(); s.submit(); }}>
            <PassphrasePair first={phrase.p1} second={phrase.p2} onChange={phrase.onPassphrase} label="Frase de tu espacio" note={SPACE_NOTE} />
            <ErrorNote message={phrase.error || undefined} todo="revisa los dos campos: lo que escribiste sigue ahí." />
          </form>
        </FlowSection>
      </FlowGrid>
      <ActionBar hint={hintOf(s)}>
        <Button onClick={onCancel}>Cancelar</Button>
        <Button type="submit" form={formId} variant="primary" disabled={busy}>
          <Server aria-hidden="true" /> {form.existing ? "Conectar mi servidor" : "Preparar mi servidor"}
        </Button>
      </ActionBar>
      <ServerSetupAside s={s} />
      <OpDialog title={form.existing ? "Conectar mi servidor" : "Preparar mi servidor"} op={op} inlineDone errorHint={<SetupFailHint />} />
    </>
  );
}
