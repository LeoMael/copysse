import { WizardAside } from "../../components/flow/WizardAside";
import { baseName, sessionTitle } from "../../lib/format";
import { authText, snapshotText } from "./handoffForm";
import type { HandoffState } from "./useHandoffForm";

/** Lo que pasará al pulsar el botón: los mismos pasos que dirá la pantalla de éxito. */
export const HANDOFF_NEXT = [
  "Ves lo que se lleva y lo confirmas (los archivos con secretos, aparte).",
  "Tu código y la conversación viajan al servidor por ssh; aquí no cambia nada.",
  "El agente sigue allí, en tmux: lo puedes ver con un comando desde cualquier terminal.",
  "Cuando termine, Inicio → En el servidor → Traer de vuelta.",
];

/** Lo elegido en «Pasar el trabajo al servidor» y lo que pasará después. */
export function HandoffAside({ s }: { s: HandoffState }) {
  const plan = s.plan.data?.ready ? s.plan.data : undefined;
  const snap = s.form.snapshot || plan?.snapshot || (s.git === false ? "rsync" : "git");
  return (
    <WizardAside next={HANDOFF_NEXT} items={[
      { label: "Proyecto", value: s.project ? baseName(s.project) : null },
      { label: "Conversación", value: s.chat ? sessionTitle(s.chat.title) : null },
      { label: "Servidor", value: s.server || null },
      { label: "Tu código", value: s.project ? snapshotText(snap, plan?.snapshot === "git" ? plan.changes : undefined) : null },
      { label: "Tu cuenta allí", value: authText(plan) },
      { label: "Archivos extra", value: s.form.files.length ? `${s.form.files.length} (con secretos)` : "Ninguno" },
    ]} />
  );
}
