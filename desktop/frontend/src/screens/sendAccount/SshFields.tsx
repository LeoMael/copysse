import { Callout } from "../../components/Callout";
import { TextField } from "../../components/form/TextField";
import { Button } from "../../components/ui/button";
import type { SendForm } from "./sendForm";

interface Props {
  form: SendForm;
  patch: (p: Partial<SendForm>) => void;
  /** Cambiar a un archivo cifrado. */
  onFile: () => void;
}

/** Enviar por SSH: requisitos claros (y la salida al archivo cifrado si no se cumplen) y el destino. */
export function SshFields({ form, patch, onFile }: Props) {
  return (
    <div className="flex flex-col gap-3">
      <Callout tone="info" title="Requisitos">
        <ul className="list-disc pl-4 text-[0.8125rem]">
          <li>Entrar por SSH con una clave o un agente SSH, sin escribir contraseña (esta app no tiene terminal para pedirla).</li>
          <li>copysse instalado en el otro equipo.</li>
        </ul>
        <p className="text-[0.8125rem]">¿No los cumples? <Button variant="link" size="sm" className="h-auto px-0" onClick={onFile}>Usa un archivo cifrado</Button>.</p>
      </Callout>
      <div className="grid gap-3 sm:grid-cols-2">
        <TextField label="Otro equipo (usuario@equipo)" value={form.host} onChange={(host) => patch({ host })} placeholder="ana@portatil" />
        <TextField label="Cuenta en el otro equipo (opcional)" value={form.remote} onChange={(remote) => patch({ remote })} placeholder="Vacío: la principal" />
      </div>
    </div>
  );
}
