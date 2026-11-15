import type { OpState } from "../../hooks/opState";
import { LineList } from "../../components/LineList";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import { Disclosure } from "../../components/ui/collapsible";
import type { AuthExportMode } from "../../bridge/types";
import { SHARED_NOTE } from "./MethodChoice";
import type { SendForm } from "./sendForm";

interface Props {
  form: SendForm;
  out: string;
  toolName: string;
  /** Lo que se llevó: con «creds» se recuerda, breve, que los dos equipos comparten la sesión. */
  mode: AuthExportMode;
  result: OpState;
  onHome: () => void;
}

export function SendAccountDone({ form, out, toolName, mode, result, onHome }: Props) {
  const actions = <Button variant="primary" onClick={onHome}>Volver al inicio</Button>;
  const details = <Disclosure label="Detalles"><LineList lines={result.result} /></Disclosure>;
  if (form.via === "ssh") {
    return (
      <SuccessPanel title={`Tu cuenta ya está en ${form.host}`} actions={actions}
        next={[`En el otro equipo abre ${toolName}: ya debería tener tu cuenta.`, "Si no, abre copysse allí → Diagnóstico.",
          ...(mode === "creds" ? [SHARED_NOTE] : [])]}>
        {details}
      </SuccessPanel>
    );
  }
  const next = ["Copia el archivo al otro equipo (USB, correo…).", "Abre copysse → Traer mi cuenta.", "Elige el archivo y escribe la frase de paso (sin navegador ni iniciar sesión).",
    "Cuando termines, borra el archivo del USB o del correo."];
  if (mode === "creds") next.push(SHARED_NOTE);
  return (
    <SuccessPanel title="Archivo cifrado listo" nextTitle="En el otro equipo" actions={actions} next={next}>
      <div className="flex flex-col gap-1">
        <p className="text-[13px] text-muted-foreground">Guardado en</p>
        <p className="break-all rounded-md border border-border bg-surface-muted px-3 py-2 font-mono text-[13px]">{out}</p>
      </div>
      {details}
    </SuccessPanel>
  );
}
