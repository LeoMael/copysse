import { RefreshCw } from "lucide-react";
import { useState, type ReactNode } from "react";
import type { StoredChatRef } from "../../bridge/contentTypes";
import { ErrorNote } from "../../components/ErrorNote";
import { OpDialog } from "../../components/op/OpDialog";
import { PageHeader } from "../../components/shell/PageHeader";
import { Button } from "../../components/ui/button";
import { Skeleton } from "../../components/ui/skeleton";
import { useServerContent } from "../../hooks/serverQueries";
import { cn } from "../../lib/cn";
import { ReceiveChatsDone } from "../receiveChats/ReceiveChatsDone";
import type { Navigate } from "../types";
import { ChatVersionsDialog } from "./ChatVersionsDialog";
import { StoredBlock } from "./StoredBlock";
import { useStoredOps } from "./useStoredOps";
import { WorkingBlock } from "./WorkingBlock";

interface Props {
  title: string;
  /** El servidor personal ("" = solo hay grupos). */
  server: string;
  /** Elegir otro de tus servidores, si hay varios. */
  picker: ReactNode;
  onNavigate: Navigate;
}

/** Lo que hay en un servidor, con sus acciones: traer (con su éxito), ver versiones y borrar del servidor. */
export function ServerContentView({ title, server, picker, onNavigate }: Props) {
  const content = useServerContent(server);
  const ops = useStoredOps();
  const [versionsOf, setVersionsOf] = useState<StoredChatRef | null>(null);
  const { op } = ops;
  if (ops.kind === "pull" && op.state.phase === "done") {
    return <ReceiveChatsDone state={op.state} dryRun={false} onHome={{ label: "Volver a En tu servidor", run: op.reset }} onReal={op.reset} />;
  }
  const { data } = content;
  return (
    <>
      <PageHeader title={title} description="El trabajo que sigue en tu servidor y las conversaciones que guardaste allí, cifradas."
        actions={<Button onClick={content.reload} disabled={content.fetching}><RefreshCw className={cn(content.fetching && "animate-spin")} aria-hidden="true" /> Volver a mirar</Button>} />
      <div className="flex flex-col gap-8">
        {picker}
        <ErrorNote message={content.error} todo="comprueba en Mi servidor que el servidor responde y pulsa «Volver a mirar»." />
        {content.loading && <div role="status" aria-label="Mirando el servidor…" className="flex flex-col gap-3"><Skeleton className="h-24" /><Skeleton className="h-40" /></div>}
        {data?.server && <WorkingBlock work={data.working} onNavigate={onNavigate} />}
        {data && <StoredBlock spaces={data.spaces} busy={op.state.phase !== "idle"} onNavigate={onNavigate}
          onPull={ops.pull} onRemove={ops.remove} onVersions={setVersionsOf} />}
      </div>
      {versionsOf && <ChatVersionsDialog chat={versionsOf} onClose={() => setVersionsOf(null)} />}
      <OpDialog title={ops.kind === "pull" ? "Traer del servidor" : "Borrar del servidor"} op={op} inlineDone={ops.kind === "pull"}
        errorHint={ops.kind === "remove" ? "Lo de este equipo no se tocó. Pulsa «Volver a mirar» para ver lo que sigue en el servidor." : undefined} />
    </>
  );
}
