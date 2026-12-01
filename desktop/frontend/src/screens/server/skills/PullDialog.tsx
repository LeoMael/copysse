import { useState } from "react";
import type { RemoteExt } from "../../../bridge/extTypes";
import { Callout } from "../../../components/Callout";
import { PluginField } from "../../../components/ext/PluginField";
import { CheckField } from "../../../components/form/CheckField";
import { Button } from "../../../components/ui/button";
import { Dialog, DialogContent, DialogFooter } from "../../../components/ui/dialog";
import { InstallTarget, useInstallTarget } from "../../receive/skills/InstallTarget";

interface Props {
  ext: RemoteExt;
  onPull: (to: { toTool: string; toAccount: string; replace: boolean; allowPlugin: boolean }) => void;
  onClose: () => void;
}

/** «Bajar a»: en qué cuenta se instala una skill del servidor. */
export function PullDialog({ ext, onPull, onClose }: Props) {
  const target = useInstallTarget();
  const [replace, setReplace] = useState(false);
  const [allowPlugin, setPlugin] = useState(false);
  return (
    <Dialog open>
      <DialogContent title={`Bajar «${ext.name}»`} onEscape={onClose} closable size="lg">
        {ext.runsCode && <Callout tone="warn">Ejecuta código cuando se usa. Antes de instalarla verás qué y lo confirmarás.</Callout>}
        <InstallTarget t={target} />
        <CheckField label="Reemplazar lo que aquí es distinto" checked={replace} onChange={setReplace} hint="Lo de aquí se guarda en un respaldo. Sin marcar, no se toca." />
        <PluginField exts={[ext]} checked={allowPlugin} onChange={setPlugin} />
        <DialogFooter>
          <Button autoFocus data-autofocus onClick={onClose}>Cancelar</Button>
          <Button variant="primary" onClick={() => onPull({ ...target.to, replace, allowPlugin })}>Bajar…</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
