import { FlowSection } from "../../../components/flow/FlowSection";
import { SERVER_USER } from "../../../lib/server";

/** Apartado 2: qué va a hacer copysse en el servidor, en llano. `login`: con qué usuario@equipo entrará ("" si aún no se sabe). */
export function SetupExplainer({ n, login }: { n: number; login: string }) {
  return (
    <FlowSection n={n} title="Qué hará copysse" status="done" description="Antes de tocar nada verás la orden exacta y tendrás que confirmarla.">
      <ul className="flex list-disc flex-col gap-1.5 pl-4 text-[0.8125rem] leading-5">
        <li>
          Crea en el servidor el usuario <strong>{SERVER_USER}</strong>, <strong>sin contraseña y sin sudo</strong>: solo se entra con la llave
          de este equipo, y un agente que trabaje allí no podrá hacerse administrador ni leer lo de otros usuarios.
        </li>
        <li>Tu usuario administrador se usa <strong>una sola vez</strong>, ahora. Si sudo pide su contraseña, te la pediremos en un campo de
          contraseña: viaja por ssh y no se guarda.</li>
        <li>Desde entonces copysse entra siempre como <strong>{login || `${SERVER_USER}@tu-servidor`}</strong>, nunca como el administrador.</li>
        <li>No crea ningún workspace: lo eliges o lo creas después, en Servidor.</li>
      </ul>
    </FlowSection>
  );
}
