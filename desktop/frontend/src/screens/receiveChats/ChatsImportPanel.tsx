import { FolderOpen, MessagesSquare, RotateCcw } from "lucide-react";
import { useState } from "react";
import { useBridge } from "../../bridge/context";
import { errorMessage } from "../../bridge/errors";
import type { BundleSummary } from "../../bridge/types";
import { ErrorNote } from "../../components/ErrorNote";
import { CheckField } from "../../components/fields";
import { OpDialog } from "../../components/op/OpDialog";
import { useToasts } from "../../components/toasts/ToastProvider";
import { Button } from "../../components/ui/button";
import { Card, CardContent, CardFooter } from "../../components/ui/card";
import { Disclosure } from "../../components/ui/collapsible";
import { Label } from "../../components/ui/input";
import { Skeleton } from "../../components/ui/skeleton";
import { useBundle } from "../../hooks/queries";
import { useOperation } from "../../hooks/useOperation";
import { BundleSummaryView } from "./BundleSummaryView";
import { EMPTY_IMPORT, type ImportForm } from "./importForm";
import { ImportTarget } from "./ImportTarget";
import { ReceiveChatsDone } from "./ReceiveChatsDone";

type Patch = (p: Partial<ImportForm>) => void;

/** Carpeta del proyecto en este equipo: por omisión la misma que en el otro; «Cambiar…» elige otra. */
function ProjectFolder({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const bridge = useBridge();
  const toast = useToasts();
  const pick = () => bridge.PickDir("Carpeta del proyecto en este equipo").then((p) => p && onChange(p), (e: unknown) => toast("error", errorMessage(e)));
  return (
    <div className="flex flex-col gap-1.5">
      <Label>Carpeta del proyecto en este equipo</Label>
      <div className="flex items-center gap-2 rounded-md border border-input bg-surface-muted/60 py-1 pl-3 pr-1">
        <FolderOpen className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
        <span className={value ? "min-w-0 flex-1 truncate font-mono text-[13px]" : "flex-1 text-sm"} role="status" aria-label="Carpeta de destino">
          {value || "La misma que en el otro equipo"}
        </span>
        {value && <Button size="sm" variant="ghost" onClick={() => onChange("")} aria-label="Usar la misma carpeta"><RotateCcw aria-hidden="true" /></Button>}
        <Button size="sm" onClick={pick}>Cambiar…</Button>
      </div>
      <p className="text-xs text-muted-foreground">Cada conversación recuerda la carpeta de su proyecto. Si aquí está en otro sitio, elígela y se corrigen las rutas.</p>
    </div>
  );
}

function Options({ form, patch, s }: { form: ImportForm; patch: Patch; s: BundleSummary }) {
  return (
    <>
      <div className="flex flex-col gap-3">
        <CheckField label="Aplicar la memoria del proyecto" checked={(form.withMemory ?? true) && s.hasMemory} disabled={!s.hasMemory}
          onChange={(withMemory) => patch({ withMemory })} hint={s.hasMemory ? "Las notas que el asistente guardó para este proyecto." : "El archivo no trae memoria."} />
        <CheckField label="Aplicar los puntos de restauración (checkpoints)" checked={(form.withCheckpoints ?? true) && s.hasCheckpoints} disabled={!s.hasCheckpoints}
          onChange={(withCheckpoints) => patch({ withCheckpoints })} hint={s.hasCheckpoints ? "Para poder deshacer cambios con /rewind." : "El archivo no trae puntos de restauración."} />
      </div>
      <Disclosure label="Opciones avanzadas">
        <div className="flex flex-col gap-3">
          <ImportTarget tool={form.tool} account={form.account} onChange={(tool, account) => patch({ tool, account })} />
          <CheckField label="Reemplazar si ya existe" checked={form.force} onChange={(force) => patch({ force })} hint="Sobrescribe una conversación que ya esté en este equipo, aunque esté abierta." />
          <CheckField label="No corregir las rutas" checked={form.noRewrite} onChange={(noRewrite) => patch({ noRewrite })} hint="Deja las rutas tal como venían del otro equipo." />
          <CheckField label="Solo simular (no escribe nada)" checked={form.dryRun} onChange={(dryRun) => patch({ dryRun })} />
        </div>
      </Disclosure>
    </>
  );
}

/** Traer conversaciones: resumen del paquete, carpeta (ya puesta), opciones plegadas y un botón. */
export function ChatsImportPanel({ path, onHome }: { path: string; onHome: { label: string; run: () => void } }) {
  const bundle = useBundle(path, true);
  const [form, setForm] = useState<ImportForm>(EMPTY_IMPORT);
  const patch: Patch = (p) => setForm((f) => ({ ...f, ...p }));
  const op = useOperation();
  const s = bundle.data;
  if (op.state.phase === "done") return <ReceiveChatsDone state={op.state} dryRun={form.dryRun} onHome={onHome} />;
  if (bundle.error) return <ErrorNote message={bundle.error} todo="pide que te vuelvan a enviar el archivo o elige otro." />;
  if (!s) return <Skeleton className="h-64" role="status" aria-label="Revisando el archivo…" />;
  const start = () => op.run((b) => b.StartImport({ path, tool: form.tool, account: form.account, destCwd: form.destCwd, force: form.force,
    noRewrite: form.noRewrite, dryRun: form.dryRun, withMemory: (form.withMemory ?? true) && s.hasMemory, withCheckpoints: (form.withCheckpoints ?? true) && s.hasCheckpoints }));
  return (
    <>
      <Card>
        <CardContent className="gap-5">
          <BundleSummaryView summary={s} />
          <ProjectFolder value={form.destCwd} onChange={(destCwd) => patch({ destCwd })} />
          <Options form={form} patch={patch} s={s} />
        </CardContent>
        <CardFooter>
          <p className="mr-auto text-xs text-muted-foreground">Antes verás el plan completo y tendrás que confirmarlo.</p>
          <Button variant="primary" onClick={() => void start()} disabled={op.state.phase !== "idle"}>
            <MessagesSquare aria-hidden="true" /> {form.dryRun ? "Simular" : "Traer conversaciones"}
          </Button>
        </CardFooter>
      </Card>
      <OpDialog title="Traer conversaciones" op={op} inlineDone />
    </>
  );
}
