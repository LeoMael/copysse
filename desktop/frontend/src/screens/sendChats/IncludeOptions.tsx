import { CheckField } from "../../components/form/CheckField";
import type { ChatsForm } from "./chatsForm";

/** Qué más va en el archivo, cada cosa explicada en una línea. */
export function IncludeOptions({ form, patch }: { form: ChatsForm; patch: (p: Partial<ChatsForm>) => void }) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <CheckField label="Memoria del proyecto" checked={form.withMemory} onChange={(withMemory) => patch({ withMemory })}
        hint="Las notas y preferencias que el asistente guardó para este proyecto." />
      <CheckField label="Puntos de restauración (checkpoints)" checked={form.withCheckpoints} onChange={(withCheckpoints) => patch({ withCheckpoints })}
        hint="Permiten volver atrás los cambios de archivos con /rewind. Hacen el archivo más grande." />
    </div>
  );
}
