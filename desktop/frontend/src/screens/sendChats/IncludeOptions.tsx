import { CheckField } from "../../components/form/CheckField";
import type { ChatsForm } from "./chatsForm";

const NOT_SHARED = "No va en un archivo para otra persona.";

/** Qué más va en el archivo, cada cosa explicada en una línea. Para otra persona no va nada más. */
export function IncludeOptions({ form, patch }: { form: ChatsForm; patch: (p: Partial<ChatsForm>) => void }) {
  return (
    <div className="grid gap-4 sm:grid-cols-2">
      <CheckField label="Memoria del proyecto" checked={form.withMemory && !form.share} disabled={form.share} onChange={(withMemory) => patch({ withMemory })}
        hint={form.share ? NOT_SHARED : "Las notas y preferencias que el asistente guardó para este proyecto."} />
      <CheckField label="Puntos de restauración (checkpoints)" checked={form.withCheckpoints && !form.share} disabled={form.share}
        onChange={(withCheckpoints) => patch({ withCheckpoints })}
        hint={form.share ? NOT_SHARED : "Permiten volver atrás los cambios de archivos con /rewind. Hacen el archivo más grande."} />
    </div>
  );
}
