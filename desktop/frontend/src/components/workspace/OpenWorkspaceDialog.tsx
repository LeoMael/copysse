import { useRef, useState } from "react";
import { useOperation } from "../../hooks/useOperation";
import { takeSecret } from "../../lib/secret";
import { ErrorNote } from "../ErrorNote";
import { PasswordField } from "../form/PasswordField";
import { OpDialog } from "../op/OpDialog";
import { Button } from "../ui/button";
import { Dialog, DialogContent, DialogFooter } from "../ui/dialog";

interface Props {
  server: string;
  name: string;
  onClose: () => void;
}

const BY_PHRASE = { label: "Frase del workspace", hint: "La que escribiste al crearlo (o su código de recuperación). copysse no la guarda y no se puede recuperar.",
  missing: "Falta la frase del workspace.", other: "Tengo un código de otro equipo" };
const BY_CODE = { label: "Código del otro equipo", hint: "Doce letras y números, como XXXX-XXXX-XXXX. Lo da el otro equipo en Servidor → Workspaces → Dar acceso; dura 10 minutos y vale una vez.",
  missing: "Falta el código.", other: "Usar la frase" };

/**
 * Abrir con la frase o con el código de un equipo que ya lo tiene abierto: se lee al enviar y se borra; este equipo guarda
 * la llave y ya no lo vuelve a pedir.
 */
export function OpenWorkspaceDialog({ server, name, onClose }: Props) {
  const pass = useRef<HTMLInputElement>(null);
  const [missing, setMissing] = useState(false);
  const [byCode, setByCode] = useState(false);
  const by = byCode ? BY_CODE : BY_PHRASE;
  const op = useOperation();
  const title = `Abrir «${name}»`;
  const open = () => {
    const secret = takeSecret(pass);
    setMissing(!secret);
    if (!secret) return void pass.current?.focus();
    void op.run((b) => (byCode ? b.StartWorkspaceOpenCode(server, name, secret) : b.StartWorkspaceOpen(server, name, secret)));
  };
  const swap = () => { takeSecret(pass); setMissing(false); setByCode(!byCode); };
  if (op.state.phase !== "idle") return <OpDialog title={title} op={op} onClosed={op.state.phase === "done" ? onClose : undefined} />;
  return (
    <Dialog open>
      <DialogContent title={title} onEscape={onClose} description={`Un workspace con frase de ${server}. Solo hace falta una vez en este equipo.`}>
        <form id="open-workspace" aria-label={title} className="flex flex-col gap-3" onSubmit={(e) => { e.preventDefault(); open(); }}>
          <PasswordField key={by.label} label={by.label} inputRef={pass} autoFocus hint={by.hint} />
          <ErrorNote message={missing ? by.missing : undefined} />
          <div><Button size="sm" variant="ghost" onClick={swap}>{by.other}</Button></div>
        </form>
        <DialogFooter>
          <Button onClick={onClose}>Cancelar</Button>
          <Button type="submit" form="open-workspace" variant="primary">Abrir</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
