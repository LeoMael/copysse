import { Callout } from "../../components/Callout";
import { SavedFile } from "../../components/flow/SavedFile";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import type { AuthExportMode } from "../../bridge/types";
import type { OpState } from "../../hooks/opState";
import type { Destination } from "../../lib/destinations";
import type { Via } from "../types";
import { SHARED_NOTE, type SendForm } from "./sendForm";
import { elsewhereSteps } from "./sendSteps";
import { ROTATION_NOTE } from "./ServerDelivery";

interface Props {
  form: SendForm;
  via: Via;
  out: string;
  toolName: string;
  /** Lo que se llevó: con «creds» se recuerda, breve, que los dos equipos comparten la sesión. */
  mode: AuthExportMode;
  /** Dónde quedó en el servidor (con `via: "server"`) y si se puso frase. */
  place?: Destination;
  asked: boolean;
  result: OpState;
  onHome: () => void;
}

function titleOf(form: SendForm, via: Via, place: Destination | undefined, asked: boolean): { title: string; description?: string } {
  if (via === "ssh") return { title: `Tu cuenta ya está en ${form.host}` };
  if (via === "server") {
    return { title: `Tu sesión te espera en ${place?.server ?? "tu servidor"}`,
      description: `Caduca en ${form.ttl === 1 ? "1 hora" : `${form.ttl} horas`} y sirve una sola vez: ${asked ? "solo se abre con la frase de entrega" : "se instala sin frase, desde un equipo tuyo ya conectado"}.` };
  }
  return { title: "Archivo cifrado listo", description: "Solo se abre con la frase de paso que acabas de escribir." };
}

/** Terminado: dónde quedó (archivo, servidor o equipo) y los pasos concretos en el otro equipo. */
export function SendAccountDone({ form, via, out, toolName, mode, place, asked, result, onHome }: Props) {
  const { title, description } = titleOf(form, via, place, asked);
  const next = elsewhereSteps(mode, via, toolName, asked, place);
  return (
    <SuccessPanel title={title} nextTitle="En el otro equipo" next={next} description={description}
      actions={<Button variant="primary" onClick={onHome}>Volver al inicio</Button>} details={result.result}>
      {via === "file" && <SavedFile path={out} locked />}
      {mode === "creds" && <Callout tone="info">{via === "server" ? ROTATION_NOTE : SHARED_NOTE}</Callout>}
    </SuccessPanel>
  );
}
