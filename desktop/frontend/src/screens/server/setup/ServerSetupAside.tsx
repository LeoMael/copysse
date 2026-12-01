import { WizardAside } from "../../../components/flow/WizardAside";
import { passphraseOk } from "../../../components/flow/passphrase";
import type { ServerSetupState } from "./useServerSetup";

/** Lo elegido en «Preparar mi servidor» y lo que pasará al pulsar el botón. */
export function ServerSetupAside({ s }: { s: ServerSetupState }) {
  const { form } = s;
  const next = form.existing
    ? ["copysse comprueba que tu usuario entra con tu llave, sin tocar nada más allí.", "Crea tu espacio (o lo abre, si ya existe) con la frase."]
    : ["Ves la orden que se ejecutará como administrador y la confirmas.", "Se crea el usuario de copysse, sin contraseña ni sudo.",
      "Se crea tu espacio cifrado. El administrador ya no se vuelve a usar."];
  return (
    <WizardAside next={next} items={[
      { label: form.existing ? "Tu usuario" : "Administrador (una vez)", value: s.targetOk ? form.target.trim() : null },
      { label: "copysse entrará como", value: s.login || null },
      { label: "Nombre en copysse", value: s.name || null },
      { label: "Frase de tu espacio", value: passphraseOk(s.phrase.pass) ? "Escrita (no se guarda)" : null },
    ]} />
  );
}
