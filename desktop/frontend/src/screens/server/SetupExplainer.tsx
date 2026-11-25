import { FlowSection } from "../../components/flow/FlowSection";
import { SERVER_USER } from "../../lib/server";

/** Apartado 2: qué va a hacer copysse en el servidor, en llano, antes de pedir nada más. */
export function SetupExplainer({ n, dedicated }: { n: number; dedicated: string }) {
  return (
    <FlowSection n={n} title="Qué hará copysse" status="done" description="Antes de tocar nada verás la orden exacta y tendrás que confirmarla.">
      <ul className="flex list-disc flex-col gap-1.5 pl-4 text-[13px] leading-5">
        <li>
          Crea en el servidor el usuario <strong>{SERVER_USER}</strong>, <strong>sin contraseña y sin sudo</strong>: solo se entra con la llave
          de este equipo, y un agente que trabaje allí no podrá hacerse administrador.
        </li>
        <li>Tu usuario administrador se usa <strong>una sola vez</strong>, ahora. Si sudo pide su contraseña, te la pediremos en un campo de
          contraseña: viaja por ssh y no se guarda.</li>
        <li>Desde entonces copysse entra siempre como <strong>{dedicated || `${SERVER_USER}@tu-servidor`}</strong>, nunca como el administrador.</li>
        <li>Si es la primera vez que te conectas a ese servidor, ábrelo antes una vez en una terminal (<code>ssh usuario@equipo</code>) para
          aceptar su huella: copysse nunca la acepta por ti.</li>
      </ul>
    </FlowSection>
  );
}
