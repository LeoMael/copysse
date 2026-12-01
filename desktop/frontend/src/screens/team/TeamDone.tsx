import type { Line } from "../../bridge/types";
import { SuccessPanel } from "../../components/SuccessPanel";
import { Button } from "../../components/ui/button";
import type { Navigate } from "../types";

interface Props {
  team: string;
  /** Se creó el grupo (si no, te uniste o diste el consentimiento). */
  created: boolean;
  result: Line[];
  onDone: () => void;
  onNavigate: Navigate;
}

function nextSteps(team: string, created: boolean) {
  const share = <>Comparte conversaciones: <strong>Servidor</strong> → <strong>Conversaciones</strong> → <strong>Dónde: Grupo {team}</strong> → <strong>Subir</strong>.
    Antes verás qué verá el grupo.</>;
  if (created) {
    return [
      <>Dale la frase del grupo a cada miembro por un canal seguro. copysse no la guarda.</>,
      <>Añade a cada miembro: <strong>Servidor</strong> → <strong>Grupos</strong> → <strong>Administrar miembros</strong> → <strong>Añadir miembro</strong>, con su llave pública.</>,
      share,
    ];
  }
  return [
    <>Trae lo que suben los demás: <strong>Servidor</strong> → <strong>Conversaciones</strong> → <strong>Dónde: Grupo {team}</strong> → <strong>Traer</strong>.
      Las de otras personas se continúan como rama tuya.</>,
    share,
  ];
}

/** Terminado: ya estás en el grupo y lo siguiente (dar la frase y las llaves, o traer y compartir). */
export function TeamDone({ team, created, result, onDone, onNavigate }: Props) {
  return (
    <SuccessPanel title={created ? `Grupo ${team} creado` : `Ya estás en el grupo ${team}`} details={result}
      description="Lo que compartas lo leerán las personas del grupo; el servidor no puede leer nada."
      next={nextSteps(team, created)}
      actions={<>
        <Button variant="primary" onClick={() => onNavigate({ screen: "server", tab: "chats", team })}>Ver conversaciones del grupo</Button>
        <Button onClick={onDone}>Ver mis grupos</Button>
      </>} />
  );
}
