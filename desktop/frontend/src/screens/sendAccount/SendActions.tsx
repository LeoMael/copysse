import { FileLock2, Send, Server } from "lucide-react";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import type { Via } from "./sendForm";

interface Props {
  hint: string;
  /** «Iniciar sesión en el otro equipo»: no hay nada que llevar. */
  login: boolean;
  via: Via;
  /** No se puede enviar ahora (falta la llave o el equipo, o hay una operación en curso). */
  disabled: boolean;
  /** El <form> al que envía el botón (está fuera de él para poder quedarse pegado abajo). */
  formId: string;
  onHome: () => void;
}

const LABEL = {
  file: <><FileLock2 aria-hidden="true" /> Crear archivo cifrado</>,
  server: <><Server aria-hidden="true" /> Dejarla en mi servidor</>,
  ssh: <><Send aria-hidden="true" /> Enviar por SSH</>,
};

/** El botón de «Llevar mi cuenta», siempre a la vista, que dice lo que hace: crear el archivo, dejarla en el servidor, enviar o Entendido. */
export function SendActions({ hint, login, via, disabled, formId, onHome }: Props) {
  return (
    <ActionBar hint={hint}>
      {login
        ? <Button variant="primary" onClick={onHome}>Entendido</Button>
        : <Button type="submit" form={formId} variant="primary" disabled={disabled}>{LABEL[via]}</Button>}
    </ActionBar>
  );
}
