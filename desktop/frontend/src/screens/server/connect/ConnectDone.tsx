import type { Line } from "../../../bridge/types";
import { SuccessPanel } from "../../../components/SuccessPanel";
import { Button } from "../../../components/ui/button";
import { InstallKeyOffer } from "./InstallKeyOffer";

interface Props {
  name: string;
  target: string;
  /** Se entró con contraseña: se ofrece no volver a pedirla. */
  withPassword: boolean;
  result: Line[];
  onSee: () => void;
}

/** Conectado: qué hacer ahora y, si se entró con contraseña, cómo no volver a escribirla. */
export function ConnectDone({ name, target, withPassword, result, onSee }: Props) {
  return (
    <SuccessPanel title={`Conectado con ${name}`} details={result} description={`copysse entra como ${target}, por ssh. No se instaló nada allí.`}
      next={[
        <>Mira qué hay: <strong>Servidor</strong> → <strong>Resumen</strong>.</>,
        <>Si ya guardabas algo desde otro equipo, ábrelo en <strong>Workspaces</strong> con tu frase; si no, crea el primero.</>,
        <>Sube lo tuyo: <strong>Llevar</strong> → <strong>Mi servidor</strong>.</>,
      ]}
      actions={<Button variant="primary" onClick={onSee}>Ver mi servidor</Button>}>
      {withPassword && <InstallKeyOffer server={name} />}
    </SuccessPanel>
  );
}
