import type { OpState } from "../../hooks/opState";
import { LineList } from "../LineList";
import { ResumeCommands } from "./ResumeCommands";

export function OpResult({ state, onClose }: { state: OpState; onClose: () => void }) {
  const ok = state.phase === "done";
  const [cls, heading] = ok ? ["text-ok", "Terminado"] : state.canceled ? ["text-muted", "Cancelado"] : ["text-error", "No se completó"];
  return (
    <section className="op-result" aria-label="Resultado">
      <h3 className={cls}>{heading}</h3>
      <LineList lines={state.result} />
      {ok && <ResumeCommands commands={state.resume} />}
      <div className="actions">
        <button type="button" className="btn btn-primary" autoFocus data-autofocus onClick={onClose}>
          Cerrar
        </button>
      </div>
    </section>
  );
}
