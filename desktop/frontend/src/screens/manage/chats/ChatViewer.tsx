import { Play, Trash2 } from "lucide-react";
import type { ChatInfo, LocalChat } from "../../../bridge/chatTypes";
import { AccountName } from "../../../components/account/AccountName";
import { Callout } from "../../../components/Callout";
import { ChatDialog } from "../../../components/chat/ChatDialog";
import { ChatReader } from "../../../components/chat/ChatReader";
import { Facts, type Fact } from "../../../components/chat/Facts";
import { ErrorNote } from "../../../components/ErrorNote";
import { LineList } from "../../../components/LineList";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Button } from "../../../components/ui/button";
import { Disclosure } from "../../../components/ui/collapsible";
import { useChatInfo } from "../../../hooks/chatQueries";
import { useAllAccounts } from "../../../hooks/queries";
import { accountOf } from "../../../lib/accounts";
import { formatDate, formatRelative, formatSize, listText } from "../../../lib/format";
import type { Act, SendOptions } from "./chatActions";
import { canTrash, mark, messagesText, sizeText, whyNoTrash } from "./chatRows";
import { chatStatus } from "./chatStatus";
import { SendMenu } from "./SendMenu";

interface Props {
  chat: LocalChat;
  toolName: string;
  send: SendOptions;
  handoff: boolean;
  act: Act;
  onClose: () => void;
}

function Details({ info: i }: { info: ChatInfo }) {
  const items: Fact[] = [["Carpeta", i.chat.cwd], ["Identificador", i.chat.id], ["Registro", i.log && `${i.log} (${formatSize(i.logSize)})`],
    ["Versión de la herramienta", listText(i.versions, "y")], ["Líneas que no se entienden", i.badLines > 0 && i.badLines]];
  return (
    <Disclosure label="Detalles">
      <div className="flex max-h-56 flex-col gap-3 overflow-y-auto" tabIndex={0} role="group" aria-label="Detalles de la conversación">
        <Facts label="Detalles" items={items} />
        {i.files.length > 0 && <ul aria-label="Lo que le pertenece" className="flex flex-col gap-0.5 text-xs text-muted-foreground">
          {i.files.map((f) => <li key={f.path} className="break-all">{f.path}{f.dir && "/"} · {formatSize(f.size)}</li>)}
        </ul>}
        {i.skipped.length > 0 && <p className="text-xs text-muted-foreground">Al borrarla no se toca (está tras un enlace): {listText(i.skipped, "y")}.</p>}
      </div>
    </Disclosure>
  );
}

/** Los datos: primero los de la lista (≈ si son aproximados) y, en cuanto llegan, los exactos. */
function ChatFacts({ chat }: { chat: LocalChat }) {
  const info = useChatInfo(chat);
  const account = <AccountName account={accountOf(useAllAccounts().data, chat.tool, chat.account)} className="whitespace-normal" />;
  const c = info.data?.chat ?? chat;
  const items: Fact[] = [["Estado", chatStatus(c).label], ["Cuenta", account], ["Proyecto", c.project], ["Rama de git", info.data?.branch ?? ""],
    ["Último uso", mark(c, "last_used", formatRelative(c.lastUsed))], ["Creada", c.created && mark(c, "created", formatDate(c.created))],
    ["Mensajes", messagesText(c)], ["Tamaño", sizeText(c)], ["Modelos", listText(info.data?.models ?? [], "y")]];
  return (
    <>
      <Facts label="Datos de la conversación" items={items} />
      <ErrorNote message={info.error} todo="cierra y vuelve a abrirla; si sigue, puede que la conversación ya no esté." />
      {info.data && <LineList lines={info.data.warnings} label="Avisos" />}
      {info.data && <Details info={info.data} />}
    </>
  );
}

/** «Ver» una conversación de este equipo: sus datos y su chat, de solo lectura, y qué hacer con ella. */
export function ChatViewer({ chat: c, toolName, send, handoff, act, onClose }: Props) {
  const actions = (
    <>
      <Button variant="ghost" className="mr-auto text-danger hover:bg-danger-soft" disabled={!canTrash(c)} title={whyNoTrash(c)} onClick={() => act("remove", c)}><Trash2 aria-hidden="true" /> Borrar…</Button>
      {c.resume && <Button onClick={() => act("continue", c)}><Play aria-hidden="true" /> Continuar…</Button>}
      <SendMenu size="md" variant="primary" label="Enviar esta conversación" onServer={send.toServer ? () => act("toServer", c) : undefined}
        onFile={send.toFile ? () => act("toFile", c) : undefined} onHandoff={handoff ? () => act("handoff", c) : undefined} />
    </>
  );
  return (
    <ChatDialog title={c.title} description={toolName} icon={<ToolIcon tool={c.tool} name={toolName} size="lg" />} actions={actions} tall={c.canRead} onClose={onClose}>
      <ChatFacts chat={c} />
      {c.canRead ? <ChatReader source={{ kind: "local", ref: { tool: c.tool, account: c.account, id: c.id } }} agent={toolName} /> : (
        <Callout title={`El chat de ${toolName} no se puede leer aquí`}>
          copysse aún no sabe leer las conversaciones de {toolName}: se ven sus datos{c.resume && ", y con «Continuar…» la abres en su propia herramienta"}.
        </Callout>
      )}
    </ChatDialog>
  );
}
