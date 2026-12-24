import { WizardAside } from "../../../components/flow/WizardAside";
import type { ServerSetupState } from "./useServerSetup";

const NEXT = ["Ves la orden que se ejecutará como administrador y la confirmas.", "Se crea el usuario de copysse, sin contraseña ni sudo.", "El administrador ya no se vuelve a usar."];

/** Lo elegido en «Preparar un usuario dedicado» y lo que pasará al pulsar el botón. */
export function ServerSetupAside({ s }: { s: ServerSetupState }) {
  return (
    <WizardAside next={NEXT} items={[
      { label: "Administrador (una vez)", value: s.targetOk ? s.form.target.trim() : null },
      { label: "copysse entrará como", value: s.login || null },
      { label: "Nombre en copysse", value: s.name || null },
    ]} />
  );
}
