import { Callout } from "../../components/Callout";
import { SavedFile } from "../../components/flow/SavedFile";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import type { AuthExportMode } from "../../bridge/types";
import type { OpState } from "../../hooks/opState";
import { SHARED_NOTE, type SendForm } from "./sendForm";
import { elsewhereSteps } from "./sendSteps";
import { ROTATION_NOTE } from "./ServerDelivery";

interface Props {
  form: SendForm;
  out: string;
  toolName: string;
  /** Lo que se llevó: con «creds» se recuerda, breve, que los dos equipos comparten la sesión. */
  mode: AuthExportMode;
  /** Nombre del servidor de la entrega (con `via: "server"`). */
  server?: string;
  result: OpState;
  onHome: () => void;
}

function titleOf(form: SendForm, server: string | undefined): { title: string; description?: string } {
  if (form.via === "ssh") return { title: `Tu cuenta ya está en ${form.host}` };
  if (form.via === "server") {
    return { title: `Tu sesión te espera en ${server ?? "tu servidor"}`,
      description: `Caduca en ${form.ttl === 1 ? "1 hora" : `${form.ttl} horas`} y sirve una sola vez: solo se abre con la frase de entrega.` };
  }
  return { title: "Archivo cifrado listo", description: "Solo se abre con la frase de paso que acabas de escribir." };
}

/** Terminado: dónde quedó (archivo, servidor o equipo) y los pasos concretos en el otro equipo. */
export function SendAccountDone({ form, out, toolName, mode, server, result, onHome }: Props) {
  const { title, description } = titleOf(form, server);
  const next = elsewhereSteps(mode, form.via, toolName);
  return (
    <SuccessPanel title={title} nextTitle="En el otro equipo" next={next} description={description}
      actions={<Button variant="primary" onClick={onHome}>Volver al inicio</Button>} details={result.result}>
      {form.via === "file" && <SavedFile path={out} locked />}
      {mode === "creds" && <Callout tone="info">{form.via === "server" ? ROTATION_NOTE : SHARED_NOTE}</Callout>}
    </SuccessPanel>
  );
}
