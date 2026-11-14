import { CheckField } from "../../components/fields";
import type { ChatsForm } from "./chatsForm";

export function StepInclude({ form, patch }: { form: ChatsForm; patch: (p: Partial<ChatsForm>) => void }) {
  return (
    <div className="stack">
      <CheckField label="Memoria del proyecto" checked={form.withMemory} onChange={(withMemory) => patch({ withMemory })}
        hint="Las notas y preferencias que el asistente guardó para este proyecto." />
      <CheckField label="Puntos de restauración (checkpoints)" checked={form.withCheckpoints} onChange={(withCheckpoints) => patch({ withCheckpoints })}
        hint="Permiten volver atrás los cambios de archivos con /rewind. Hacen el archivo más grande." />
      <p className="muted">Si dudas, déjalo así: la conversación se lleva igual.</p>
    </div>
  );
}
