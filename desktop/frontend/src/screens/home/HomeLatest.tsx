import { ArrowUpFromLine, Copy, MessagesSquare, MonitorUp } from "lucide-react";
import { useState } from "react";
import type { LocalChat } from "../../bridge/chatTypes";
import { AccountName } from "../../components/account/AccountName";
import { CopyButton } from "../../components/CopyButton";
import { EmptyState } from "../../components/EmptyState";
import { ErrorNote } from "../../components/ErrorNote";
import { SectionHeader } from "../../components/shell/SectionHeader";
import { ToolIcon } from "../../components/tool/ToolIcon";
import { Badge } from "../../components/ui/badge";
import { Button } from "../../components/ui/button";
import { Card } from "../../components/ui/card";
import { Skeleton } from "../../components/ui/skeleton";
import { useChats } from "../../hooks/chatQueries";
import { useAllAccounts, useTools } from "../../hooks/queries";
import { lastUsedServer, useServers } from "../../hooks/serverQueries";
import { accountOf, toolsWithManyAccounts, type AccountNamed } from "../../lib/accounts";
import { formatRelative, sessionTitle } from "../../lib/format";
import { toolNameIn, usable } from "../../lib/tools";
import { chatStatus } from "../manage/chats/chatStatus";
import { ContinueDialog } from "../manage/chats/ContinueDialog";
import { goTo } from "../manage/chats/goTo";
import { NEW_HANDOFF, type Navigate } from "../types";

/** Cuántas: las que pasan de tres, solo si Inicio va en dos columnas (lo último tiene su propia columna). */
const SHOWN = 6;

interface RowProps {
  chat: LocalChat;
  toolName: string;
  /** Su cuenta, si su herramienta tiene varias (null = no hace falta decirla). */
  account: AccountNamed | null;
  onSend: () => void;
  /** Está traspasada: antes de dar la orden para continuarla hay que avisar. */
  onContinue: () => void;
  /** Pasarla al servidor; null = no se puede (sin servidor, abierta o su herramienta no sabe). */
  onHandoff: (() => void) | null;
}

/** La orden para continuarla. De una traspasada no se copia sin más: antes, el aviso de que las dos partes se separan. */
function ResumeButton({ chat: c, title, onContinue }: { chat: LocalChat; title: string; onContinue: () => void }) {
  if (!c.resume) return null;
  if (c.state !== "handed_off") return <CopyButton text={c.resume} label="Copiar comando" />;
  return <Button size="sm" onClick={onContinue} aria-label={`Continuar «${title}»`}><Copy aria-hidden="true" /> Copiar comando…</Button>;
}

function Row({ chat: c, toolName, account, onSend, onContinue, onHandoff }: RowProps) {
  const title = sessionTitle(c.title);
  const status = chatStatus(c);
  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3 @max-[62rem]/page:nth-[n+4]:hidden">
      <ToolIcon tool={c.tool} name={toolName} size="sm" />
      <span className="flex min-w-48 flex-1 flex-col">
        <span className="truncate text-sm font-medium" title={title}>{title}</span>
        <span className="truncate text-xs text-muted-foreground">
          {toolName}{account && <> · <AccountName account={account} /></>}
          {[c.project, formatRelative(c.lastUsed)].filter(Boolean).map((t) => ` · ${t}`)}
        </span>
      </span>
      <Badge tone={status.tone}>{status.label}</Badge>
      <span className="flex flex-wrap gap-1.5">
        <ResumeButton chat={c} title={title} onContinue={onContinue} />
        <Button size="sm" onClick={onSend} aria-label={`Enviar «${title}»`}><ArrowUpFromLine aria-hidden="true" /> Enviar</Button>
        {onHandoff && <Button size="sm" variant="ghost" onClick={onHandoff} aria-label={`Pasar «${title}» al servidor`}><MonitorUp aria-hidden="true" /> Pasar al servidor</Button>}
      </span>
    </li>
  );
}

/** «Seguir lo último»: las conversaciones más recientes de este equipo, para continuarlas, enviarlas o pasarlas al servidor. */
export function HomeLatest({ onNavigate }: { onNavigate: Navigate }) {
  const chats = useChats();
  const tools = useTools().data;
  const accounts = useAllAccounts().data;
  const many = toolsWithManyAccounts(accounts);
  const server = lastUsedServer(useServers().data);
  const [asking, setAsking] = useState<LocalChat | null>(null);
  const list = (chats.data?.chats ?? []).filter((c) => !c.archived).slice(0, SHOWN);
  const canHandoff = (c: LocalChat) => server && c.state === "idle" && tools?.some((t) => t.id === c.tool && usable(t, "handoff"));
  return (
    <section aria-label="Seguir lo último" className="flex flex-col gap-3">
      <SectionHeader title="Seguir lo último">
        <Button size="sm" variant="link" className="px-0" onClick={() => onNavigate({ screen: "manage", tab: "chats" })}>Ver todas</Button>
      </SectionHeader>
      <ErrorNote message={chats.error} todo="mira el diagnóstico en Este equipo." />
      {chats.loading && <Skeleton className="h-32" role="status" aria-label="Cargando conversaciones…" />}
      {chats.data && list.length === 0 && <EmptyState icon={<MessagesSquare />} title="Aún no hay conversaciones en este equipo.">Cuando uses Claude Code, Codex o Antigravity, aparecerán aquí.</EmptyState>}
      {list.length > 0 && (
        <Card><ul className="divide-y divide-border">
          {list.map((c) => {
            const from = { tool: c.tool, account: c.account, chats: [c.id] };
            return <Row key={`${c.tool}/${c.account}/${c.id}`} chat={c} toolName={toolNameIn(tools, c.tool)}
              account={many.has(c.tool) ? accountOf(accounts, c.tool, c.account) : null}
              onSend={() => onNavigate({ screen: "send", what: "chats", ...from })}
              onContinue={() => setAsking(c)}
              onHandoff={canHandoff(c) ? () => onNavigate({ screen: "server", tab: "sessions", handoff: NEW_HANDOFF, ...from }) : null} />;
          })}
        </ul></Card>
      )}
      {asking && <ContinueDialog chat={asking} onBack={() => onNavigate(goTo("back", asking))} onClose={() => setAsking(null)} />}
    </section>
  );
}
