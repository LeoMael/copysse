import { Callout } from "../../components/Callout";
import { SavedFile } from "../../components/flow/SavedFile";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import type { AuthExportMode } from "../../bridge/types";
import type { OpState } from "../../hooks/opState";
import { SHARED_NOTE, type SendForm } from "./sendForm";
import { elsewhereSteps } from "./sendSteps";

interface Props {
  form: SendForm;
  out: string;
  toolName: string;
  /** Lo que se llevó: con «creds» se recuerda, breve, que los dos equipos comparten la sesión. */
  mode: AuthExportMode;
  result: OpState;
  onHome: () => void;
}

/** Terminado: dónde quedó el archivo (o a qué equipo se envió) y los pasos concretos en el otro equipo. */
export function SendAccountDone({ form, out, toolName, mode, result, onHome }: Props) {
  const ssh = form.via === "ssh";
  const next = elsewhereSteps(mode, form.via, toolName);
  return (
    <SuccessPanel title={ssh ? `Tu cuenta ya está en ${form.host}` : "Archivo cifrado listo"} nextTitle="En el otro equipo" next={next}
      description={ssh ? undefined : "Solo se abre con la frase de paso que acabas de escribir."}
      actions={<Button variant="primary" onClick={onHome}>Volver al inicio</Button>} details={result.result}>
      {!ssh && <SavedFile path={out} locked />}
      {mode === "creds" && <Callout tone="info">{SHARED_NOTE}</Callout>}
    </SuccessPanel>
  );
}
