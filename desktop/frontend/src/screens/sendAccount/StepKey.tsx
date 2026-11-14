import { useEffect, useRef, useState } from "react";
import type { TokenSetup } from "../../bridge/types";
import { CommandBox } from "../../components/CommandBox";
import { PasswordField } from "../../components/fields";
import { useToasts } from "../../components/toasts/ToastProvider";
import { useOperation, type Operation } from "../../hooks/useOperation";
import { takeSecret } from "../../lib/secret";
import { AutoKey } from "./StepKeyAuto";

interface Props {
  setup: TokenSetup;
  tool: string;
  account: string;
  /** Cómo se llama la cuenta para el usuario (correo o comando). */
  who: string;
  /** Operación del método manual (StartTokenInstall); su diálogo lo pinta el asistente. */
  op: Operation;
  /** La llave quedó guardada por el método automático: volver a pedir TokenSetupInfo. */
  onSaved: () => void;
}

/** Método manual: crear la llave en una terminal y pegarla. La llave viaja una vez y el campo se borra. */
function ManualKey({ setup, tool, account, op, why }: Pick<Props, "setup" | "tool" | "account" | "op"> & { why: boolean }) {
  const keyRef = useRef<HTMLInputElement>(null);
  const toast = useToasts();
  const save = () => {
    const token = takeSecret(keyRef);
    if (!token) return toast("warn", "Pega primero la llave.");
    void op.run((b) => b.StartTokenInstall(tool, account, token));
  };
  return (
    <form className="stack" aria-label="Crear la llave a mano" onSubmit={(e) => { e.preventDefault(); save(); }}>
      {why && <p className="note note-warn">No se pudo crear la llave automáticamente. Hazlo a mano: son tres pasos y tarda un minuto.</p>}
      <ol className="next-steps"><li>Abre una terminal y ejecuta este comando:</li></ol>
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

/**
 * Paso "Crear la llave": primero el método automático (sin terminal); si falla con fallback o el
 * usuario lo prefiere, el manual. Salir del paso con el automático en marcha lo cancela.
 */
export function StepKey({ setup, tool, account, who, op, onSaved }: Props) {
  const auto = useOperation();
  const [manual, setManual] = useState(false);
  const { phase, fallback, opId } = auto.state;
  const { cancel } = auto;
  const running = phase === "running" && opId !== null;
  useEffect(() => { if (phase === "done") onSaved(); }, [phase, onSaved]);
  // A mano con el automático en marcha (también si aún arrancaba): se cancela.
  useEffect(() => { if (manual && running) cancel(); }, [manual, running, cancel]);
  const cancelRef = useRef(cancel);
  useEffect(() => { cancelRef.current = running ? cancel : () => {}; }, [running, cancel]);
  useEffect(() => () => cancelRef.current(), []);

  if (setup.hasToken || phase === "done") return <p className="note note-ok" role="status">✓ Llave guardada. Sigue con el paso siguiente.</p>;
  const fellBack = phase === "error" && fallback;
  const toManual = () => setManual(true);
  const toAuto = () => { auto.reset(); setManual(false); };
  return (
    <div className="stack">
      {manual || fellBack
        ? <ManualKey setup={setup} tool={tool} account={account} op={op} why={fellBack} />
        : <AutoKey command={setup.command} who={who} op={auto} onStart={() => void auto.run((b) => b.StartTokenSetup(tool, account))} />}
      <p>
        {manual || fellBack
          ? <button type="button" className="link-btn link-accent" onClick={toAuto}>Probar el método automático</button>
          : <button type="button" className="link-btn link-accent" onClick={toManual}>Prefiero hacerlo a mano</button>}
      </p>
    </div>
  );
}
