import { FolderOpen } from "lucide-react";
import { useBridge } from "../../../bridge/context";
import { errorMessage } from "../../../bridge/errors";
import { TextField } from "../../../components/form/TextField";
import { FlowSection } from "../../../components/flow/FlowSection";
import { useToasts } from "../../../components/toasts/ToastProvider";
import { Button } from "../../../components/ui/button";
import { Disclosure } from "../../../components/ui/collapsible";
import type { ServerSetupState } from "./useServerSetup";

/** La llave privada de este equipo para un usuario que ya existe (--identity); vacía, la que elija ssh. */
function IdentityField({ s }: { s: ServerSetupState }) {
  const bridge = useBridge();
  const toast = useToasts();
  const pick = () => bridge.PickFile("Tu llave ssh privada", "*")
    .then((p) => p && s.patch({ identity: p }), (e: unknown) => toast("error", errorMessage(e)));
  return (
    <TextField label="Tu llave ssh (opcional)" value={s.form.identity} onChange={(identity) => s.patch({ identity })}
      placeholder="La que use tu ssh" hint="La llave privada de este equipo con la que entras en ese usuario, con su ruta completa. copysse solo le dice a ssh cuál es.">
      <Button onClick={pick}><FolderOpen aria-hidden="true" /> Elegir…</Button>
    </TextField>
  );
}

/**
 * Apartado 2: dónde está el servidor y, según la opción elegida, tu usuario o el administrador (que copysse usa una
 * sola vez). En «Opciones avanzadas», el nombre en copysse y, con tu usuario, su llave ssh.
 */
export function SetupWhereSection({ n, s }: { n: number; s: ServerSetupState }) {
  const { form, patch } = s;
  const example = form.existing ? "mael@vps.example.com" : "root@vps.example.com";
  const label = form.existing ? "Tu usuario en el servidor (usuario@equipo)" : "Administrador del servidor (usuario@equipo)";
  const hint = s.showTargetError ? `Escríbelo como usuario@equipo; por ejemplo, ${example}.`
    : form.existing ? "Un usuario normal en el que ya entras con tu llave ssh. Mejor uno que no sea root ni tenga sudo."
      : "Un usuario con sudo, o root. copysse lo usa una sola vez, ahora, para crear el suyo.";
  return (
    <FlowSection n={n} title="Dónde está tu servidor" status={s.targetOk ? "done" : "active"}
      description="Tu servidor SSH (un VPS, un NAS, el ordenador de casa…). El nombre puede ser uno de tu ~/.ssh/config.">
      <TextField label={label} value={form.target} onChange={(target) => patch({ target })} placeholder={example} hint={hint} />
      <Disclosure label="Opciones avanzadas">
        <div className="flex flex-col gap-3">
          <TextField label="Nombre en copysse (opcional)" value={form.name} onChange={(name) => patch({ name })}
            placeholder={s.name || "Del nombre del equipo"} hint="Solo minúsculas, números y guiones. Sirve para distinguirlo si tienes varios." />
          {form.existing && <IdentityField s={s} />}
        </div>
      </Disclosure>
    </FlowSection>
  );
}
