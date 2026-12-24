import { TextField } from "../../../components/form/TextField";
import { FlowSection } from "../../../components/flow/FlowSection";
import { Disclosure } from "../../../components/ui/collapsible";
import type { ServerSetupState } from "./useServerSetup";

const EXAMPLE = "root@vps.example.com";

/** Apartado 1: dónde está el servidor y su administrador, que copysse usa una sola vez. En «Opciones avanzadas», su nombre aquí. */
export function SetupWhereSection({ n, s, formId }: { n: number; s: ServerSetupState; formId: string }) {
  const { form, patch } = s;
  return (
    <FlowSection n={n} title="Dónde está tu servidor" status={s.targetOk ? "done" : "active"}
      description="Tu servidor SSH (un VPS, un NAS, el ordenador de casa…). El nombre puede ser uno de tu ~/.ssh/config.">
      <form id={formId} aria-label="Preparar un usuario dedicado" className="flex flex-col gap-4" onSubmit={(e) => { e.preventDefault(); s.submit(); }}>
        <TextField label="Administrador del servidor (usuario@equipo)" value={form.target} onChange={(target) => patch({ target })} placeholder={EXAMPLE}
          hint={s.showTargetError ? `Escríbelo como usuario@equipo; por ejemplo, ${EXAMPLE}.` : "Un usuario con sudo, o root. copysse lo usa una sola vez, ahora, para crear el suyo."} />
        <Disclosure label="Opciones avanzadas">
          <TextField label="Nombre en copysse (opcional)" value={form.name} onChange={(name) => patch({ name })}
            placeholder={s.name || "Del nombre del equipo"} hint="Solo minúsculas, números y guiones. Sirve para distinguirlo si tienes varios." />
        </Disclosure>
      </form>
    </FlowSection>
  );
}
