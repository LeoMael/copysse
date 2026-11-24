import { FileLock2, Send } from "lucide-react";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";

interface Props {
  hint: string;
  /** «Iniciar sesión en el otro equipo»: no hay nada que llevar. */
  login: boolean;
  ssh: boolean;
  /** No se puede enviar ahora (falta la llave o el equipo, o hay una operación en curso). */
  disabled: boolean;
  /** El <form> al que envía el botón (está fuera de él para poder quedarse pegado abajo). */
  formId: string;
  onHome: () => void;
}

/** El botón de «Llevar mi cuenta», siempre a la vista, que dice lo que hace: Crear archivo cifrado, Enviar por SSH o Entendido. */
export function SendActions({ hint, login, ssh, disabled, formId, onHome }: Props) {
  return (
    <ActionBar hint={hint}>
      {login
        ? <Button variant="primary" onClick={onHome}>Entendido</Button>
        : <Button type="submit" form={formId} variant="primary" disabled={disabled}>
            {ssh ? <><Send aria-hidden="true" /> Enviar por SSH</> : <><FileLock2 aria-hidden="true" /> Crear archivo cifrado</>}
          </Button>}
    </ActionBar>
  );
}
