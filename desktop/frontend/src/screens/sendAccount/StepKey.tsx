import { useRef } from "react";
import type { TokenSetup } from "../../bridge/types";
import { CommandBox } from "../../components/CommandBox";
import { PasswordField } from "../../components/fields";
import { useToasts } from "../../components/toasts/ToastProvider";
import type { Operation } from "../../hooks/useOperation";
import { takeSecret } from "../../lib/secret";

interface Props {
  setup: TokenSetup;
  tool: string;
  account: string;
  op: Operation;
}

/** Crear la llave en una terminal y pegarla. La llave viaja una vez y el campo se borra. */
export function StepKey({ setup, tool, account, op }: Props) {
  const keyRef = useRef<HTMLInputElement>(null);
  const toast = useToasts();
  if (setup.hasToken) return <p className="note note-ok">✓ Llave guardada. Sigue con el paso siguiente.</p>;
  const save = () => {
    const token = takeSecret(keyRef);
    if (!token) return toast("warn", "Pega primero la llave.");
    void op.run((b) => b.StartTokenInstall(tool, account, token));
  };
  return (
    <form className="stack" aria-label="Crear la llave" onSubmit={(e) => { e.preventDefault(); save(); }}>
      <ol className="next-steps">
        <li>Abre una terminal y ejecuta este comando:</li>
      </ol>
      <CommandBox command={setup.command} />
      <ol className="next-steps" start={2}>
        <li>Aprueba el acceso en el navegador que se abre.</li>
        <li>Copia la llave que aparece en la terminal y pégala aquí.</li>
      </ol>
      <PasswordField label="Pega la llave" inputRef={keyRef} hint="No se guarda en ningún sitio de la app: se envía una vez y el campo se vacía." />
      <div className="actions actions-start">
        <button type="submit" className="btn btn-primary" disabled={op.state.phase !== "idle"}>Guardar llave</button>
      </div>
    </form>
  );
}
