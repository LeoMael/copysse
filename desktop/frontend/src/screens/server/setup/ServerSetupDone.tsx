import type { Line } from "../../../bridge/types";
import { SuccessPanel } from "../../../components/SuccessPanel";
import { Button } from "../../../components/ui/button";
import type { Navigate } from "../../types";

interface Props {
  /** usuario@equipo con el que entra copysse. */
  login: string;
  /** Es un usuario que ya tenías, no el que crea copysse. */
  existing: boolean;
  name: string;
  result: Line[];
  onDone: () => void;
  onNavigate: Navigate;
}

/** Terminado: con qué usuario entra copysse y qué hacer ahora (aquí y en tus otros equipos). */
export function ServerSetupDone({ login, existing, name, result, onDone, onNavigate }: Props) {
  return (
    <SuccessPanel title="Tu servidor está listo" details={result}
      description={existing
        ? `copysse entra en ${name} como ${login}, con tu llave. Lo que guardes va cifrado; si pasas el trabajo, el agente podrá leer todo lo de ese usuario.`
        : `copysse entra en ${name} como ${login}, sin contraseña ni sudo; tu administrador ya no se usa.`}
      next={[
        <>Sube tus conversaciones: <strong>Llevar</strong> → <strong>Mi servidor</strong>.</>,
        <>En tu otro equipo: abre copysse → <strong>Servidor</strong> → <strong>Preparar mi servidor</strong>, con {existing ? "el mismo usuario" : "el mismo servidor"} y la
          misma frase de tu espacio.</>,
        <>Para llevar tu cuenta sin archivo: <strong>Llevar</strong> → <strong>Cuenta</strong> → <strong>Mi servidor</strong>.</>,
      ]}
      actions={<>
        <Button variant="primary" onClick={onDone}>Ver mi servidor</Button>
        <Button onClick={() => onNavigate({ screen: "send", what: "chats", via: "server" })}>Llevar conversaciones</Button>
      </>} />
  );
}
