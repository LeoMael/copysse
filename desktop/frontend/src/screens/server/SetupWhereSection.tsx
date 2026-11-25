import { CheckField } from "../../components/form/CheckField";
import { TextField } from "../../components/form/TextField";
import { FlowSection } from "../../components/flow/FlowSection";
import { Disclosure } from "../../components/ui/collapsible";
import type { ServerSetupState } from "./useServerSetup";

/**
 * Apartado 1: dónde está el servidor. Lo normal es el administrador (que copysse usa una sola vez); en
 * «Opciones avanzadas», el nombre en copysse y «Ya creé el usuario de copysse» (entonces se escribe ese).
 */
export function SetupWhereSection({ n, s }: { n: number; s: ServerSetupState }) {
  const { form, patch } = s;
  const label = form.existing ? "Usuario de copysse en el servidor (usuario@equipo)" : "Administrador del servidor (usuario@equipo)";
  const hint = s.showTargetError ? "Escríbelo como usuario@equipo; por ejemplo, root@vps.example.com."
    : form.existing ? "El usuario que ya preparaste para copysse: entra con tu llave ssh, sin contraseña."
      : "Un usuario con sudo, o root. copysse lo usa una sola vez, ahora, para crear el suyo.";
  return (
    <FlowSection n={n} title="Dónde está tu servidor" status={s.targetOk ? "done" : "active"}
      description="Tu servidor SSH (un VPS, un NAS, el ordenador de casa…). El nombre puede ser uno de tu ~/.ssh/config.">
      <TextField label={label} value={form.target} onChange={(target) => patch({ target })} placeholder="root@vps.example.com" hint={hint} />
      <Disclosure label="Opciones avanzadas">
        <div className="flex flex-col gap-3">
          <TextField label="Nombre en copysse (opcional)" value={form.name} onChange={(name) => patch({ name })}
            placeholder={s.name || "Del nombre del equipo"} hint="Solo minúsculas, números y guiones. Sirve para distinguirlo si tienes varios." />
          <CheckField label="Ya creé el usuario de copysse en el servidor" checked={form.existing} onChange={(existing) => patch({ existing })}
            hint="copysse no usará ningún administrador: solo comprobará que ese usuario entra y creará tu espacio." />
        </div>
      </Disclosure>
    </FlowSection>
  );
}
