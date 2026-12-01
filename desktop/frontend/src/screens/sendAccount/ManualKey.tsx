import { useRef } from "react";
import { Callout } from "../../components/Callout";
import { CommandBox } from "../../components/CommandBox";
import { PasswordField } from "../../components/form/PasswordField";
import { LineList } from "../../components/LineList";
import { useToasts } from "../../components/toasts/ToastProvider";
import { Button } from "../../components/ui/button";
import type { Operation } from "../../hooks/useOperation";
import { takeSecret } from "../../lib/secret";

interface Props {
  /** El comando que crea la llave (p. ej., `claude setup-token`). */
  command: string;
  tool: string;
  account: string;
  /** El automático falló y pidió este método: se dice por qué estás aquí. */
  why: boolean;
  op: Operation;
}

/** Método manual: crear la llave en una terminal y pegarla. La llave viaja una vez y el campo se borra. */
export function ManualKey({ command, tool, account, why, op }: Props) {
  const keyRef = useRef<HTMLInputElement>(null);
  const toast = useToasts();
  const { phase, canceled, result } = op.state;
  const rejected = phase === "error" && !canceled;
  const busy = phase === "starting" || phase === "running";
  const save = () => {
    const token = takeSecret(keyRef);
    if (!token.trim()) return toast("warn", "Pega primero la salida de la terminal.");
    void op.run((b) => b.StartTokenInstall(tool, account, token));
  };
  return (
    <section className="flex flex-col gap-3" aria-label="Crear la llave a mano">
      {why && <Callout tone="warn">No se pudo crear la llave automáticamente. Hazlo a mano: son tres pasos y tarda un minuto.</Callout>}
      <p className="text-[0.8125rem]">1. Abre una terminal y ejecuta este comando:</p>
      <CommandBox command={command} />
      <p className="text-[0.8125rem]">2. Autoriza el acceso en el navegador de este equipo. 3. Copia lo que aparece en la terminal (entero, o solo la llave) y pégalo aquí:</p>
      <div className="flex flex-wrap items-end gap-2">
        <div className="min-w-48 flex-1"><PasswordField label={`Pega la salida de ${command} (se extrae la llave)`} inputRef={keyRef} /></div>
        <Button variant="primary" disabled={busy} onClick={save}>Guardar llave</Button>
      </div>
      <p className="text-xs text-muted-foreground">No se guarda en ningún sitio de la app: se envía una vez y el campo se vacía.</p>
      {/* El backend rechazó lo pegado: su mensaje, tal cual, junto al campo. */}
      {rejected && <Callout tone="warn" role="alert" plain><LineList lines={result} /></Callout>}
    </section>
  );
}
