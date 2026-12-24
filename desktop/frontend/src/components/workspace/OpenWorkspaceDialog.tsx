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

/** «Abrir con tu frase»: la frase se lee al enviar y se borra; este equipo guarda la llave y ya no la vuelve a pedir. */
export function OpenWorkspaceDialog({ server, name, onClose }: Props) {
  const pass = useRef<HTMLInputElement>(null);
  const [missing, setMissing] = useState(false);
  const op = useOperation();
  const title = `Abrir «${name}»`;
  const open = () => {
    const secret = takeSecret(pass);
    setMissing(!secret);
    if (!secret) return void pass.current?.focus();
    void op.run((b) => b.StartWorkspaceOpen(server, name, secret));
  };
  if (op.state.phase !== "idle") return <OpDialog title={title} op={op} onClosed={op.state.phase === "done" ? onClose : undefined} />;
  return (
    <Dialog open>
      <DialogContent title={title} onEscape={onClose} description={`Un workspace con frase de ${server}. Solo hace falta una vez en este equipo.`}>
        <form id="open-workspace" aria-label={title} className="flex flex-col gap-3" onSubmit={(e) => { e.preventDefault(); open(); }}>
          <PasswordField label="Frase del workspace" inputRef={pass} autoFocus hint="La que escribiste al crearlo. copysse no la guarda y no se puede recuperar." />
          <ErrorNote message={missing ? "Falta la frase del workspace." : undefined} />
        </form>
        <DialogFooter>
          <Button onClick={onClose}>Cancelar</Button>
          <Button type="submit" form="open-workspace" variant="primary">Abrir</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
