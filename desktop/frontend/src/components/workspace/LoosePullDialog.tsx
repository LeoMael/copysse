import { useRef, useState } from "react";
import type { LooseItem, LoosePullReq } from "../../bridge/workspaceTypes";
import { looseTitle } from "../../lib/loose";
import { takeSecret } from "../../lib/secret";
import { InstallTarget, useInstallTarget } from "../../screens/receive/skills/InstallTarget";
import { Callout } from "../Callout";
import { ErrorNote } from "../ErrorNote";
import { CheckField } from "../form/CheckField";
import { PasswordField } from "../form/PasswordField";
import { Button } from "../ui/button";
import { Dialog, DialogContent, DialogFooter } from "../ui/dialog";

interface Props {
  server: string;
  item: LooseItem;
  onPull: (req: LoosePullReq, secret: string) => void;
  onClose: () => void;
}

const REPLACE_HINT = "Lo de aquí se guarda en un respaldo. Sin marcar, si ya está no se toca.";
const PLUGIN_HINT = "Un plugin puede ejecutar código al abrir una sesión, sin usarlo. Marcado, verás qué ejecuta y lo confirmarás.";

/** «Bajar» algo suelto: su frase, si la lleva, y dónde se instala. La frase se lee al enviar y se borra. */
export function LoosePullDialog({ server, item, onPull, onClose }: Props) {
  const target = useInstallTarget();
  const pass = useRef<HTMLInputElement>(null);
  const [missing, setMissing] = useState(false);
  const [replace, setReplace] = useState(false);
  const [allowPlugin, setPlugin] = useState(false);
  const locked = item.mode === "passphrase";
  const skill = item.kind === "skill";
  const submit = () => {
    const secret = locked ? takeSecret(pass) : "";
    setMissing(locked && !secret);
    if (locked && !secret) return void pass.current?.focus();
    const to = skill ? target.to : { toTool: "", toAccount: "" };
    onPull({ server, id: item.id, tool: to.toTool, account: to.toAccount, cwd: "", replace, allowPlugin }, secret);
  };
  return (
    <Dialog open>
      <DialogContent title={`Bajar «${looseTitle(item)}»`} onEscape={onClose} size={skill ? "lg" : "md"}>
        <form id="loose-pull" aria-label="Bajar algo suelto" className="flex flex-col gap-4" onSubmit={(e) => { e.preventDefault(); submit(); }}>
          {locked ? <PasswordField label="Su frase" inputRef={pass} autoFocus hint="La que se puso al subirla. copysse no la guarda." />
            : <Callout tone="warn">Se subió sin cifrar: quien administre {server} pudo cambiarla. Bájala solo si te fías.</Callout>}
          <ErrorNote message={missing ? "Falta su frase." : undefined} />
          {skill && <InstallTarget t={target} />}
          {item.kind !== "account" && <CheckField label="Reemplazar lo que aquí ya esté" checked={replace} onChange={setReplace} hint={REPLACE_HINT} />}
          {skill && <CheckField label="Instalarla también si es un plugin" checked={allowPlugin} onChange={setPlugin} hint={PLUGIN_HINT} />}
        </form>
        <DialogFooter>
          <Button onClick={onClose}>Cancelar</Button>
          <Button type="submit" form="loose-pull" variant="primary">Bajar…</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
