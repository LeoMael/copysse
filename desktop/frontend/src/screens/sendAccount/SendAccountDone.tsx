import type { OpState } from "../../hooks/opState";
import { LineList } from "../../components/LineList";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import { Disclosure } from "../../components/ui/collapsible";
import type { SendForm } from "./sendForm";

interface Props {
  form: SendForm;
  out: string;
  toolName: string;
  result: OpState;
  onHome: () => void;
}

export function SendAccountDone({ form, out, toolName, result, onHome }: Props) {
  const actions = <Button variant="primary" onClick={onHome}>Volver al inicio</Button>;
  const details = <Disclosure label="Detalles"><LineList lines={result.result} /></Disclosure>;
  if (form.via === "ssh") {
    return (
      <SuccessPanel title={`Tu cuenta ya está en ${form.host}`} actions={actions}
        next={[`En el otro equipo abre ${toolName}: ya debería tener tu cuenta.`, "Si no, abre copysse allí → Diagnóstico."]}>
        {details}
      </SuccessPanel>
    );
  }
  const next = ["Copia el archivo al otro equipo (USB, correo…).", "Abre copysse → Traer mi cuenta.", "Elige el archivo y escribe la frase de paso.",
    "Cuando termines, borra el archivo del USB o del correo."];
  if (form.intent === "move") next.push(`No vuelvas a usar ${toolName} en este equipo: si lo haces, uno de los dos se cerrará.`);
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
