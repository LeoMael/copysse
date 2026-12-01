import { ChevronUp, RefreshCw } from "lucide-react";
import { useRef, useState } from "react";
import { cn } from "../../lib/cn";
import { countText } from "../../lib/format";
import { EmptyState } from "../EmptyState";
import { ErrorNote } from "../ErrorNote";
import { LineList } from "../LineList";
import { Button } from "../ui/button";
import { Skeleton } from "../ui/skeleton";
import { olderRanges } from "./chatBlocks";
import { ChatRange } from "./ChatRange";
import { pageSize, useSourcePage, type ChatSource, type SourcePage } from "./chatSource";
import { MessageList } from "./MessageList";
import { useChatScroll } from "./useChatScroll";

function Status({ tail, first }: { tail: SourcePage; first: number }) {
  const { page } = tail;
  if (!page) return null;
  const bad = page.badLines > 0 && `${countText(page.badLines, "línea no se entendió", "líneas no se entendieron")}`;
  return (
    <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
      <p aria-live="polite">{[page.total >= 0 && countText(page.total, "entrada", "entradas"), first > 1 && `se ven desde la ${first}`, bad].filter(Boolean).join(" · ")}</p>
      <Button size="sm" variant="ghost" disabled={tail.fetching} onClick={tail.reload}>
        <RefreshCw className={cn(tail.fetching && "animate-spin")} aria-hidden="true" /> Volver a leer
      </Button>
    </div>
  );
}

/**
 * Un chat, de solo lectura: los últimos mensajes y, hacia arriba, «Ver anteriores» por páginas. El texto es siempre texto
 * plano. La zona de mensajes recibe el foco: se recorre con las flechas, Av Pág e Inicio/Fin.
 */
export function ChatReader({ source, agent }: { source: ChatSource; agent: string }) {
  const size = pageSize(source);
  const tail = useSourcePage(source, -size, size);
  const [starts, setStarts] = useState<number[]>([]);
  const messages = tail.page?.messages ?? [];
  const tailFirst = messages[0]?.n ?? 1;
  const first = Math.min(starts[0] ?? tailFirst, tailFirst);
  const box = useRef<HTMLDivElement>(null);
  const scroll = useChatScroll(box, tail.page !== undefined);
  const older = () => {
    const next = Math.max(1, first - size);
    scroll.hold();
    setStarts((s) => [next, ...s]);
    if (next === 1) box.current?.focus();
  };
  return (
    <section aria-label="El chat" className="flex min-h-72 flex-1 flex-col gap-2">
      <Status tail={tail} first={first} />
      <LineList lines={tail.warnings} label="Avisos del chat" />
      <div ref={box} role="region" aria-label="Mensajes del chat" tabIndex={0} data-autofocus onScroll={scroll.onScroll}
        className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto rounded-lg border border-border bg-background p-4 [overflow-anchor:none]">
        <ErrorNote message={tail.error} todo="vuelve a intentarlo con «Volver a leer» o cierra y ábrelo otra vez.">
          {!tail.page && <div><Button size="sm" disabled={tail.fetching} onClick={tail.reload}>Volver a leer</Button></div>}
        </ErrorNote>
        {tail.loading && <div role="status" aria-label="Leyendo el chat…" className="flex flex-col gap-3"><Skeleton className="ml-auto h-14 w-2/3" /><Skeleton className="h-24" /><Skeleton className="h-16" /></div>}
        {tail.page && messages.length === 0 && <EmptyState bare title="Esta conversación no tiene mensajes." />}
        {first > 1 && <Button size="sm" className="mx-auto" onClick={older}><ChevronUp aria-hidden="true" /> Ver anteriores</Button>}
        {messages.length > 0 && first === 1 && <p className="text-center text-xs text-muted-foreground">Aquí empieza la conversación</p>}
        {olderRanges(starts, tailFirst).map((r) => <ChatRange key={r.from} source={source} agent={agent} {...r} onGrow={scroll.grown} />)}
        {messages.length > 0 && <MessageList messages={messages} agent={agent} />}
      </div>
    </section>
  );
}
