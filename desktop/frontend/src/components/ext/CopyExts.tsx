import { useState } from "react";
import type { ExtItem } from "../../bridge/extTypes";
import { useOperation, type Operation } from "../../hooks/useOperation";
import { AccountPicker } from "../account/AccountPicker";
import { Callout } from "../Callout";
import { CheckField } from "../form/CheckField";
import { OpDialog } from "../op/OpDialog";
import { Button } from "../ui/button";
import { Dialog, DialogContent, DialogFooter } from "../ui/dialog";
import { bySource, codeText, type ExtSource } from "./extView";
import { PluginField } from "./PluginField";
import { SecretsField } from "./SecretsField";
import { useExtDest } from "./useExtDest";
import { usePlaces } from "./usePlaces";

interface FormProps {
  source: ExtSource;
  /** Cuántas cuentas de origen quedan después. */
  left: number;
  op: Operation;
  onClose: () => void;
}

function CopyForm({ source, left, op, onClose }: FormProps) {
  const { place } = usePlaces();
  const dest = useExtDest(source);
  const [replace, setReplace] = useState(false);
  const [withSecrets, setSecrets] = useState(false);
  const [allowPlugin, setPlugin] = useState(false);
  const { items } = source;
  const code = codeText(items);
  const copy = () => dest.value && void op.run((b) => b.StartExtCopy({ refs: items, toTool: dest.value!.tool, toAccount: dest.value!.account, replace, withSecrets, allowPlugin }));
  return (
    <Dialog open>
      <DialogContent title={`Copiar ${items.length === 1 ? `«${items[0]!.name}»` : `${items.length} skills`} a otra cuenta`} description={`De ${place(source)}`} onEscape={onClose} closable size="lg">
        {left > 0 && <Callout>Se copian por cuentas, una cada vez. Después {left === 1 ? "queda otra cuenta" : `quedan otras ${left} cuentas`} de origen.</Callout>}
        {dest.value ? <AccountPicker groups={dest.groups} value={dest.value} onChange={dest.set} label="A qué cuenta" />
          : <p className="text-[0.8125rem]">No hay otra cuenta a la que copiarla.</p>}
        {code && <Callout tone="warn" title={code}><p>Antes de instalar verás qué y lo confirmarás.</p></Callout>}
        <CheckField label="Reemplazar lo que ya hay con otro contenido" checked={replace} onChange={setReplace} hint="Lo de antes se guarda en un respaldo. Sin marcar, no se toca." />
        <PluginField exts={items} checked={allowPlugin} onChange={setPlugin} />
        <SecretsField checked={withSecrets} onChange={setSecrets} hint="Los archivos se copian tal cual, con lo que lleven escrito; los servidores MCP y los plugins todavía no se copian." />
        <DialogFooter>
          <Button autoFocus data-autofocus onClick={onClose}>Cancelar</Button>
          <Button variant="primary" disabled={!dest.value} onClick={copy}>Copiar…</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

/**
 * Copiar a otra cuenta o herramienta de este equipo: a cuál, si se reemplaza y si van los secretos. Es de una cuenta por
 * operación: si son de varias, se hace una detrás de otra.
 */
export function CopyExts({ items, onClose }: { items: ExtItem[]; onClose: () => void }) {
  const [sources] = useState(() => bySource(items));
  const [at, setAt] = useState(0);
  const op = useOperation();
  const idle = op.state.phase === "idle";
  const next = () => (op.state.phase === "done" && at + 1 < sources.length ? setAt(at + 1) : onClose());
  const source = sources[at];
  if (!source) return null;
  return (
    <>
      {idle && <CopyForm key={source.key} source={source} left={sources.length - at - 1} op={op} onClose={onClose} />}
      <OpDialog title="Copiar a otra cuenta" op={op} onClosed={next} />
    </>
  );
}
