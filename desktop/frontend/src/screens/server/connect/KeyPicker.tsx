import { FolderOpen } from "lucide-react";
import { useBridge } from "../../../bridge/context";
import { errorMessage } from "../../../bridge/errors";
import { ErrorNote } from "../../../components/ErrorNote";
import { SelectField } from "../../../components/form/SelectField";
import { useToasts } from "../../../components/toasts/ToastProvider";
import { Button } from "../../../components/ui/button";
import { useLocalKeys } from "../../../hooks/spaceQueries";
import { baseName } from "../../../lib/format";

const AUTO = "__auto";

/** Con qué llave: la que elija ssh, una de ~/.ssh u otra del disco. copysse solo sabe su ruta. */
export function KeyPicker({ value, onChange }: { value: string; onChange: (path: string) => void }) {
  const bridge = useBridge();
  const toast = useToasts();
  const keys = useLocalKeys();
  const list = keys.data ?? [];
  const options = [{ value: AUTO, label: "La que elija ssh" }, ...list.map((k) => ({ value: k.path, label: k.name, hint: [k.type, k.dedicated && "de copysse"].filter(Boolean).join(" · ") }))];
  if (value && !list.some((k) => k.path === value)) options.push({ value, label: baseName(value), hint: value });
  const pick = () => bridge.PickSSHKey().then((p) => { if (p) onChange(p); }, (e: unknown) => toast("error", errorMessage(e)));
  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-end gap-2">
        <SelectField label="Llave" value={value || AUTO} onChange={(v) => onChange(v === AUTO ? "" : v)} options={options} className="min-w-52 flex-1" />
        <Button onClick={pick}><FolderOpen aria-hidden="true" /> Elegir otra…</Button>
      </div>
      <ErrorNote message={keys.error && `No se pudieron mirar tus llaves: ${keys.error}`} todo="deja que ssh elija o búscala con «Elegir otra…»." />
      <p className="text-xs text-muted-foreground">Si la llave tiene frase, te la pediremos al conectar.</p>
    </div>
  );
}
