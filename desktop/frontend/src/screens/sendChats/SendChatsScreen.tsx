import { FileArchive } from "lucide-react";
import { useState } from "react";
import { useBridge } from "../../bridge/context";
import type { Session } from "../../bridge/types";
import { ErrorNote } from "../../components/ErrorNote";
import { CheckField, SelectField, TextField } from "../../components/fields";
import { LineList } from "../../components/LineList";
import { OpDialog } from "../../components/op/OpDialog";
import { PathField } from "../../components/PathField";
import { Page, PageHeader } from "../../components/shell/PageHeader";
import { ToolGate } from "../../components/ToolGate";
import { Button } from "../../components/ui/button";
import { Card, CardContent, CardFooter } from "../../components/ui/card";
import { Skeleton } from "../../components/ui/skeleton";
import { useExportPath, useSessions } from "../../hooks/queries";
import { useDebounced } from "../../hooks/useDebounced";
import { useOperation } from "../../hooks/useOperation";
import { useSelection } from "../../hooks/useSelection";
import { useToolAccount, type ToolAccount } from "../../hooks/useToolAccount";
import { accountLabel } from "../../lib/accounts";
import { filterSessions } from "../../lib/filter";
import { baseName, plural } from "../../lib/format";
import type { Navigate, WizardProps } from "../types";
import { EMPTY_CHATS, type ChatsForm } from "./chatsForm";
import { ConversationList } from "./ConversationList";
import { SendChatsDone } from "./SendChatsDone";

type Patch = (p: Partial<ChatsForm>) => void;
const ALL = "__all";

function projects(items: Session[]): string[] {
  return [...new Set(items.map((s) => s.cwd))].sort();
}

function Filters({ ta, form, patch, items }: { ta: ToolAccount; form: ChatsForm; patch: Patch; items: Session[] }) {
  return (
    <div className="grid gap-3 sm:grid-cols-[1fr_1fr_1.2fr]">
      {ta.accounts.length > 1 && (
        <SelectField label="Cuenta" value={ta.account} onChange={ta.setAccount} options={ta.accounts.map((a) => ({ value: a.name, label: accountLabel(a) }))} />
      )}
      <SelectField label="Proyecto" value={form.project || ALL} onChange={(v) => patch({ project: v === ALL ? "" : v })}
        options={[{ value: ALL, label: "Todos los proyectos" }, ...projects(items).map((p) => ({ value: p, label: baseName(p), hint: p }))]} />
      <TextField type="search" label="Buscar" value={form.query} onChange={(query) => patch({ query })} placeholder="Parte del título o carpeta" />
    </div>
  );
}

function Include({ form, patch }: { form: ChatsForm; patch: Patch }) {
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      <CheckField label="Memoria del proyecto" checked={form.withMemory} onChange={(withMemory) => patch({ withMemory })}
        hint="Las notas y preferencias que el asistente guardó para este proyecto." />
      <CheckField label="Puntos de restauración (checkpoints)" checked={form.withCheckpoints} onChange={(withCheckpoints) => patch({ withCheckpoints })}
        hint="Permiten volver atrás los cambios de archivos con /rewind. Hacen el archivo más grande." />
    </div>
  );
}

function SendChatsForm({ ta, onNavigate }: { ta: ToolAccount; onNavigate: Navigate }) {
  const bridge = useBridge();
  const toolId = ta.tool?.id ?? "";
  const [form, setForm] = useState<ChatsForm>(EMPTY_CHATS);
  const patch: Patch = (p) => setForm((f) => ({ ...f, ...p }));
  const list = useSessions(toolId, ta.account);
  const query = useDebounced(form.query);
  const items = filterSessions((list.data?.items ?? []).filter((s) => !form.project || s.cwd === form.project), query);
  const selection = useSelection(`${toolId}:${ta.account}`);
  const defOut = useExportPath(toolId, ta.account, form.project);
  const out = form.out ?? defOut.data ?? "";
  const op = useOperation();
  const n = selection.ids.length;
  if (op.state.phase === "done") return <SendChatsDone out={out} count={n} result={op.state.result} onHome={() => onNavigate({ screen: "home" })} />;
  const start = () => op.run((b) => b.StartExport({ tool: toolId, account: ta.account, ids: selection.ids, project: form.project,
    withMemory: form.withMemory, withCheckpoints: form.withCheckpoints, out }));
  return (
    <>
      <form aria-label="Llevar conversaciones" onSubmit={(e) => { e.preventDefault(); void start(); }}>
        <Card>
          <CardContent className="gap-5">
            <Filters ta={ta} form={form} patch={patch} items={list.data?.items ?? []} />
            <ErrorNote message={list.error} todo="comprueba la carpeta o elige otra cuenta." />
            <LineList lines={list.data?.warnings ?? []} label="Avisos" />
            {list.data ? <ConversationList items={items} selection={selection} /> : !list.error && <Skeleton className="h-64" role="status" aria-label="Cargando conversaciones…" />}
            <Include form={form} patch={patch} />
            <PathField label="Dónde guardar el archivo" value={out} onChange={(o) => patch({ out: o })} pickLabel="Cambiar…"
              onPick={() => bridge.SaveFile("Guardar conversaciones", baseName(out) || "conversaciones.copysse")} />
          </CardContent>
          <CardFooter>
            <p className="mr-auto text-[13px] text-muted-foreground" aria-live="polite">
              {n === 0 ? "Marca al menos una conversación." : `${n} ${plural(n, "conversación marcada", "conversaciones marcadas")}`}
            </p>
            <Button type="submit" variant="primary" disabled={!out || n === 0 || op.state.phase !== "idle"}><FileArchive aria-hidden="true" /> Crear archivo</Button>
          </CardFooter>
        </Card>
      </form>
      <OpDialog title="Llevar conversaciones" op={op} inlineDone />
    </>
  );
}

/** Llevar conversaciones a otro equipo: una pantalla con la lista, qué incluir y dónde guardar. */
export function SendChatsScreen({ tool, account, onNavigate }: WizardProps) {
  const ta = useToolAccount("export", { tool, account });
  return (
    <Page wide>
      <PageHeader title="Llevar conversaciones a otro equipo" description="Marca las conversaciones y crea un archivo para continuarlas en otro PC." />
      <ToolGate ta={ta} cap="export" what="llevar conversaciones" onTool={(id) => onNavigate({ screen: "sendChats", tool: id })}>
        <SendChatsForm key={ta.tool?.id} ta={ta} onNavigate={onNavigate} />
      </ToolGate>
    </Page>
  );
}
