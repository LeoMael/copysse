import { LineList } from "../../components/LineList";
import { SuccessPanel } from "../../components/SuccessPanel";
import type { OpState } from "../../hooks/opState";
import type { SendForm } from "./sendForm";

interface Props {
  form: SendForm;
  out: string;
  toolName: string;
  result: OpState;
  onHome: () => void;
}

export function SendAccountDone({ form, out, toolName, result, onHome }: Props) {
  const actions = <button type="button" className="btn btn-primary" onClick={onHome}>Volver al inicio</button>;
  const details = (
    <details className="details">
      <summary>Detalles</summary>
      <LineList lines={result.result} />
    </details>
  );
  if (form.via === "ssh") {
    return (
      <SuccessPanel title={`Tu cuenta ya está en ${form.host}`} actions={actions}
        next={[`En el otro equipo abre ${toolName}: ya debería tener tu cuenta.`, "Si no, abre copysse allí → Diagnóstico."]}>
        {details}
      </SuccessPanel>
    );
  }
  return (
    <SuccessPanel title="Archivo cifrado listo" nextTitle="En el otro equipo" actions={actions} next={[
      "Copia el archivo al otro equipo (USB, correo…).",
      "Abre copysse → Traer mi cuenta.",
      "Elige el archivo y escribe la frase de paso.",
      "Cuando termines, borra el archivo del USB o del correo.",
    ]}>
      <p>Guardado en:</p>
      <p className="path-box mono">{out}</p>
      {details}
    </SuccessPanel>
  );
}
