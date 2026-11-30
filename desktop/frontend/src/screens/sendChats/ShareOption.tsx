import { Callout } from "../../components/Callout";
import { CheckField } from "../../components/form/CheckField";
import type { ChatsForm } from "./chatsForm";

/** Para quién es el archivo: tus equipos (va todo) u otra persona (se tapa lo que copysse reconoce). */
export function ShareOption({ form, patch }: { form: ChatsForm; patch: (p: Partial<ChatsForm>) => void }) {
  return (
    <div className="flex flex-col gap-3">
      <CheckField label="Es para otra persona" checked={form.share} onChange={(share) => patch({ share })}
        hint="copysse tapa lo que reconoce de tus instrucciones, la memoria y los datos de tu cuenta (email). Sin marcar, el archivo los lleva: es para tus equipos." />
      {form.share && (
        <Callout tone="warn">
          <p>Podrá leer las conversaciones completas, también los archivos que leyó el asistente. Lo que escribas o pegues y lo
            que salga de comandos viaja tal cual. Antes de crear el archivo verás lo que se tapa y los posibles secretos.</p>
        </Callout>
      )}
    </div>
  );
}
