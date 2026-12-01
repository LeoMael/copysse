import { FlowSection } from "../../components/flow/FlowSection";
import { teamUser } from "../../lib/team";

/** Qué hará copysse al crear el grupo, en llano, antes de pedir la frase. */
export function TeamExplainer({ n, team }: { n: number; team: string }) {
  const user = teamUser(team || "grupo");
  return (
    <FlowSection n={n} title="Qué hará copysse" status="done" description="Antes de tocar nada verás la orden exacta y tendrás que confirmarla.">
      <ul className="flex list-disc flex-col gap-1.5 pl-4 text-[0.8125rem] leading-5">
        <li>Crea en el servidor el usuario <strong>{user}</strong>, <strong>sin contraseña y sin sudo</strong>. Cada miembro entra con su llave,
          que solo sirve para el almacén de este grupo: sin terminal, sin reenvíos.</li>
        <li>Añade la llave de este equipo como primer miembro. Al resto los añades después, con su llave pública.</li>
        <li>Crea el grupo cifrado con su frase: el servidor no puede leerlo, <strong>las personas del grupo sí</strong>.</li>
        <li>Te pedirá una vez tu consentimiento: las personas del grupo podrán leer las conversaciones completas que subas, con las salidas de
          comandos y los archivos que el agente leyó.</li>
      </ul>
    </FlowSection>
  );
}
