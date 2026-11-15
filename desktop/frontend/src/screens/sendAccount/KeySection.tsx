import { CircleCheck } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import type { TokenSetup } from "../../bridge/types";
import { Callout } from "../../components/Callout";
import { CommandBox } from "../../components/CommandBox";
import { PasswordField } from "../../components/fields";
import { LineList } from "../../components/LineList";
import { OpDialog } from "../../components/op/OpDialog";
import { useToasts } from "../../components/toasts/ToastProvider";
import { Button } from "../../components/ui/button";
import { useOperation, type Operation } from "../../hooks/useOperation";
import { takeSecret } from "../../lib/secret";
import { AutoKey } from "./AutoKey";

interface Props {
  setup: TokenSetup;
  tool: string;
  account: string;
  /** Cómo se llama la cuenta para el usuario (correo o comando). */
  who: string;
}

/** Lo primero que se lee: el navegador se abre AQUÍ, una vez; el otro equipo no lo necesitará. */
function BrowserNote() {
  return (
    <section className="flex flex-col gap-1 text-[13px]" aria-label="Dónde se abre el navegador">
      <p>
        Se abre el navegador <strong>en este equipo</strong>, una sola vez, para autorizar la llave (si ya tienes claude.ai
        abierto, es un clic en «Autorizar»). En el otro equipo no hará falta navegador: solo importarás el archivo.
      </p>
      <p className="text-muted-foreground">
        Si tu navegador ya tiene claude.ai abierto, solo verás la página «Autorizar»: un clic, sin email ni códigos por correo.
        Si te pide iniciar sesión, es porque el navegador no tiene la sesión de claude.ai abierta.
      </p>
    </section>
  );
}

/** Método manual: crear la llave en una terminal y pegarla. La llave viaja una vez y el campo se borra. */
function ManualKey({ setup, tool, account, why, op }: Omit<Props, "who"> & { why: boolean; op: Operation }) {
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
      <p className="text-[13px]">1. Abre una terminal y ejecuta este comando:</p>
      <CommandBox command={setup.command} />
      <p className="text-[13px]">2. Autoriza el acceso en el navegador de este equipo. 3. Copia lo que aparece en la terminal (entero, o solo la llave) y pégalo aquí:</p>
      <div className="flex items-end gap-2">
        <div className="flex-1"><PasswordField label={`Pega la salida de ${setup.command} (se extrae la llave)`} inputRef={keyRef} /></div>
        <Button variant="primary" disabled={busy} onClick={save}>Guardar llave</Button>
      </div>
      <p className="text-xs text-muted-foreground">No se guarda en ningún sitio de la app: se envía una vez y el campo se vacía.</p>
      {/* El backend rechazó lo pegado: su mensaje, tal cual, junto al campo. */}
      {rejected && <Callout tone="warn" role="alert" plain><LineList lines={result} /></Callout>}
    </section>
  );
}

/**
 * La llave de acceso, en línea: primero el método automático (sin terminal); si falla con fallback o el
 * usuario lo prefiere, el manual. Dejar la sección con el automático en marcha lo cancela.
 */
export function KeySection({ setup, tool, account, who }: Props) {
  const auto = useOperation();
  // El diálogo del método manual vive aquí: sigue abierto con su resultado aunque la llave ya esté guardada.
  const manualOp = useOperation();
  const [manual, setManual] = useState(false);
  const { phase, fallback, opId } = auto.state;
  const { cancel } = auto;
  const running = phase === "running" && opId !== null;
  useEffect(() => { if (manual && running) cancel(); }, [manual, running, cancel]);
  const cancelRef = useRef(cancel);
  useEffect(() => { cancelRef.current = running ? cancel : () => {}; }, [running, cancel]);
  useEffect(() => () => cancelRef.current(), []);

  const fellBack = phase === "error" && fallback;
  const toAuto = () => { auto.reset(); setManual(false); };
  const saved = setup.hasToken || phase === "done";
  return (
    <>
      {saved ? (
        <Callout tone="ok" role="status" plain>
          <p className="flex items-center gap-2 font-medium"><CircleCheck className="size-4 text-success" aria-hidden="true" />Llave guardada.</p>
        </Callout>
      ) : (
        <div className="flex flex-col gap-3 rounded-lg border border-border p-4">
          <p className="text-sm font-medium">Primero, crea la llave</p>
          <BrowserNote />
          {manual || fellBack
            ? <ManualKey setup={setup} tool={tool} account={account} why={fellBack} op={manualOp} />
            : <AutoKey command={setup.command} who={who} op={auto} onStart={() => void auto.run((b) => b.StartTokenSetup(tool, account))} />}
          <Button variant="link" size="sm" className="w-fit" onClick={manual || fellBack ? toAuto : () => setManual(true)}>
            {manual || fellBack ? "Probar el método automático" : "Prefiero hacerlo a mano"}
          </Button>
        </div>
      )}
      {/* En el mismo sitio siempre: el diálogo sigue abierto con su resultado aunque la llave ya esté guardada. */}
      <OpDialog title="Guardar la llave" op={manualOp} inlineError />
    </>
  );
}
