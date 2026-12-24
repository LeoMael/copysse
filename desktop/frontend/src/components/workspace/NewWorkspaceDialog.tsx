import { useState } from "react";
import { useBridge } from "../../bridge/context";
import { errorMessage } from "../../bridge/errors";
import { useOperation } from "../../hooks/useOperation";
import { validName } from "../../lib/server";
import { Callout } from "../Callout";
import { ErrorNote } from "../ErrorNote";
import { PassphrasePair } from "../flow/PassphrasePair";
import { usePassphrasePair } from "../flow/usePassphrasePair";
import { TextField } from "../form/TextField";
import { OpDialog } from "../op/OpDialog";
import { Button } from "../ui/button";
import { Dialog, DialogContent, DialogFooter } from "../ui/dialog";
import { RadioCard, RadioGroup } from "../ui/radio-group";

const PHRASE = "Frase del workspace";
const PHRASE_NOTE = "Apúntala: la pedirá cada equipo nuevo. copysse no la guarda y, sin ella y sin otro equipo que ya lo tenga abierto, lo guardado no se puede recuperar.";

/** Lo que se acepta al no cifrar (el backend lo vuelve a confirmar como peligro). */
function PlainRisk({ server }: { server: string }) {
  return (
    <Callout tone="danger" title="Sin cifrar: el servidor puede leerlo todo">
      <p className="text-[0.8125rem]">Quien administre {server}, o entre con ese usuario, podrá leer enteras tus conversaciones y tus skills, y cambiarlas sin que se note.
        Úsalo solo si el servidor es tuyo y nadie más entra. Un workspace no cambia de tipo después.</p>
    </Callout>
  );
}

type Mode = "phrase" | "code" | "plain";

/** Crear un workspace: su nombre y si va con frase (recomendado), con un código que genera copysse o sin cifrar. */
export function NewWorkspaceDialog({ server, onClose }: { server: string; onClose: () => void }) {
  const [name, setName] = useState("");
  const [mode, setMode] = useState<Mode>("phrase");
  const [failed, setFailed] = useState("");
  const bridge = useBridge();
  const [tried, setTried] = useState(false);
  const { take, ...phrase } = usePassphrasePair();
  const op = useOperation();
  const ok = validName(name);
  const withCode = async () => {
    const path = await bridge.SaveFile("Guardar el código de recuperación", `copysse-${name.trim()}-recuperacion.txt`);
    if (path) await op.run((b) => b.StartWorkspaceNewRecovery(server, name.trim(), path));
  };
  const create = () => {
    setTried(true);
    if (!ok) return;
    if (mode === "code") return void withCode().catch((e: unknown) => setFailed(errorMessage(e)));
    const secret = mode === "phrase" ? take("frase del workspace") : "";
    if (secret === null) return;
    void op.run((b) => b.StartWorkspaceNew(server, name.trim(), mode === "phrase", secret));
  };
  if (op.state.phase !== "idle") return <OpDialog title="Crear un workspace" op={op} onClosed={op.state.phase === "done" ? onClose : undefined} />;
  return (
    <Dialog open>
      <DialogContent title="Crear un workspace" size="lg" onEscape={onClose} description={`Una carpeta tuya en ${server} para tus conversaciones, tus skills y tus cuentas.`}>
        <form id="new-workspace" aria-label="Crear un workspace" className="flex flex-col gap-4" onSubmit={(e) => { e.preventDefault(); create(); }}>
          <TextField label="Nombre" value={name} onChange={setName} placeholder="trabajo"
            hint={tried && !ok ? "Escríbelo con minúsculas, números y guiones; por ejemplo, «trabajo»." : "Minúsculas, números y guiones. Se ve en el servidor."} />
          <RadioGroup aria-label="Cómo se guarda" value={mode} onValueChange={(v) => setMode(v as Mode)}>
            <RadioCard value="phrase" title="Con frase" recommended>Va cifrado: solo lo leen los equipos donde escribas la frase.</RadioCard>
            <RadioCard value="code" title="Con un código de recuperación">También va cifrado, pero la frase la genera copysse y se guarda en un archivo que eliges ahora.</RadioCard>
            <RadioCard value="plain" title="Sin cifrar" tone="warn">Sin frase en ningún equipo, pero lo puede leer quien administre el servidor.</RadioCard>
          </RadioGroup>
          {mode === "phrase" && <PassphrasePair first={phrase.p1} second={phrase.p2} onChange={phrase.onPassphrase} label={PHRASE} note={PHRASE_NOTE} />}
          {mode === "code" && <Callout tone="warn">Guarda ese archivo fuera de este equipo (un gestor de contraseñas o un papel): sin él, y sin otro equipo que ya lo tenga abierto, lo guardado no se puede recuperar.</Callout>}
          {mode === "plain" && <PlainRisk server={server} />}
          <ErrorNote message={failed || (mode === "phrase" && phrase.error) || undefined} todo="revisa los dos campos: lo que escribiste sigue ahí." />
        </form>
        <DialogFooter>
          <Button onClick={onClose}>Cancelar</Button>
          <Button type="submit" form="new-workspace" variant="primary">Crear</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
