import { useLayoutEffect } from "react";
import { ErrorNote } from "../ErrorNote";
import { Button } from "../ui/button";
import { Skeleton } from "../ui/skeleton";
import { MAX_PAGE, useSourcePage, type ChatSource } from "./chatSource";
import type { Range } from "./chatBlocks";
import { MessageList } from "./MessageList";

interface Props extends Range {
  source: ChatSource;
  agent: string;
  /** El tramo cambió de alto (empieza a cargar o ya se ve): quien lo contiene conserva su sitio. */
  onGrow: (loaded: boolean) => void;
}

/** Un tramo de mensajes anteriores. Si la página se queda corta (pesa mucho), el resto llega en otra. */
export function ChatRange({ source, agent, from, to, onGrow }: Props) {
  const { page, error, loading, reload } = useSourcePage(source, from, Math.min(MAX_PAGE, to - from + 1));
  useLayoutEffect(() => onGrow(page !== undefined || error !== undefined), [page, error, onGrow]);
  if (error && !page) return <ErrorNote message={error}><div><Button size="sm" onClick={reload}>Volver a intentarlo</Button></div></ErrorNote>;
  if (loading || !page) return <div role="status" aria-label="Cargando mensajes anteriores…"><Skeleton className="h-24" /></div>;
  const last = page.messages[page.messages.length - 1]?.n ?? to;
  return (
    <>
      <MessageList messages={page.messages} agent={agent} />
      {page.more && last < to && <ChatRange source={source} agent={agent} from={last + 1} to={to} onGrow={onGrow} />}
    </>
  );
}
