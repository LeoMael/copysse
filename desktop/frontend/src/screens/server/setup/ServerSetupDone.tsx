import type { Line } from "../../../bridge/types";
import { SuccessPanel } from "../../../components/SuccessPanel";
import { Button } from "../../../components/ui/button";
import type { Navigate } from "../../types";

interface Props {
  /** usuario@equipo con el que entra copysse. */
  login: string;
  name: string;
  result: Line[];
  onDone: () => void;
  onNavigate: Navigate;
}

/** Terminado: con qué usuario entra copysse y qué hacer ahora (aquí y en tus otros equipos). */
export function ServerSetupDone({ login, name, result, onDone, onNavigate }: Props) {
  return (
    <SuccessPanel title="Tu servidor está listo" details={result} description={`copysse entra en ${name} como ${login}, sin contraseña ni sudo; tu administrador ya no se usa.`}
      next={[
        <>Crea tu primer workspace en <strong>Servidor</strong> → <strong>Workspaces</strong>, o abre el que ya tenías con su frase.</>,
        <>Sube lo tuyo: <strong>Llevar</strong> → <strong>Mi servidor</strong>.</>,
        <>En tu otro equipo, haz lo mismo con este servidor: se añadirá su llave al mismo usuario.</>,
      ]}
      actions={<>
        <Button variant="primary" onClick={onDone}>Ver mi servidor</Button>
        <Button onClick={() => onNavigate({ screen: "server", tab: "spaces" })}>Crear un workspace</Button>
      </>} />
  );
}
