import { FlowSection } from "../../../components/flow/FlowSection";
import { SERVER_USER } from "../../../lib/server";

interface Props {
  n: number;
  /** Con qué usuario@equipo entrará copysse ("" si aún no se sabe). */
  login: string;
  existing: boolean;
}

const FINGERPRINT = (
  <li>Si es la primera vez que te conectas a ese servidor, ábrelo antes una vez en una terminal (<code>ssh usuario@equipo</code>) para
    aceptar su huella: copysse nunca la acepta por ti.</li>
);

/** Con un usuario que ya existe: qué se toca, qué riesgo tiene guardar y qué cambia al pasar el trabajo. */
function UseItems({ login }: { login: string }) {
  return (
    <>
      <li>Entra como <strong>{login || "tu usuario"}</strong> con tu llave ssh, <strong>sin administrador</strong>. En el servidor solo crea la
        carpeta del almacén (<code>~/.copysse-hub</code>), que solo puede leer ese usuario; no cambia nada más.</li>
      <li><strong>Guardar conversaciones es de bajo riesgo:</strong> van cifradas con la frase de tu espacio y allí no se ejecuta nada.</li>
      <li><strong>Pasar el trabajo es distinto:</strong> el agente correría como ese usuario y podría leer todo lo suyo (llaves, otros proyectos).
        Para eso se recomienda el usuario dedicado de copysse; con este, te lo avisaremos antes y lo confirmarás.</li>
      <li>Si ese usuario puede hacerse administrador (root, sudo, docker…), copysse lo marcará como peligro: un agente que corra allí podría usarlo.</li>
      {FINGERPRINT}
    </>
  );
}

/** Con el usuario de copysse: lo que hace el administrador, una sola vez. */
function CreateItems({ login }: { login: string }) {
  return (
    <>
      <li>
        Crea en el servidor el usuario <strong>{SERVER_USER}</strong>, <strong>sin contraseña y sin sudo</strong>: solo se entra con la llave
        de este equipo, y un agente que trabaje allí no podrá hacerse administrador ni leer lo de otros usuarios.
      </li>
      <li>Tu usuario administrador se usa <strong>una sola vez</strong>, ahora. Si sudo pide su contraseña, te la pediremos en un campo de
        contraseña: viaja por ssh y no se guarda.</li>
      <li>Desde entonces copysse entra siempre como <strong>{login || `${SERVER_USER}@tu-servidor`}</strong>, nunca como el administrador.</li>
      {FINGERPRINT}
    </>
  );
}

/** Apartado 3: qué va a hacer copysse en el servidor, en llano, antes de pedir nada más. */
export function SetupExplainer({ n, login, existing }: Props) {
  return (
    <FlowSection n={n} title="Qué hará copysse" status="done"
      description={existing ? "Solo registrar ese usuario y crear o abrir tu espacio." : "Antes de tocar nada verás la orden exacta y tendrás que confirmarla."}>
      <ul className="flex list-disc flex-col gap-1.5 pl-4 text-[0.8125rem] leading-5">
        {existing ? <UseItems login={login} /> : <CreateItems login={login} />}
      </ul>
    </FlowSection>
  );
}
