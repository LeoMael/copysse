import { LineList } from "../../components/LineList";
import { SuccessPanel } from "../../components/SuccessPanel";
import type { Line } from "../../bridge/types";

export function SendChatsDone({ out, count, result, onHome }: { out: string; count: number; result: Line[]; onHome: () => void }) {
  return (
    <SuccessPanel title={`${count === 1 ? "1 conversación lista" : `${count} conversaciones listas`} para llevar`} nextTitle="En el otro equipo"
      next={["Copia el archivo al otro equipo (USB, correo…).", "Abre copysse → Traer conversaciones.", "Elige el archivo y sigue los pasos."]}
      actions={<button type="button" className="btn btn-primary" onClick={onHome}>Volver al inicio</button>}>
      <p>Guardado en:</p>
      <p className="path-box mono">{out}</p>
      <details className="details">
        <summary>Detalles</summary>
        <LineList lines={result} />
      </details>
    </SuccessPanel>
  );
}
