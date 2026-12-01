import { Eye } from "lucide-react";
import type { ChatVersion, StoredChatRef } from "../../../bridge/contentTypes";
import { ErrorNote } from "../../../components/ErrorNote";
import { Button } from "../../../components/ui/button";
import { Card } from "../../../components/ui/card";
import { Dialog, DialogContent, DialogFooter } from "../../../components/ui/dialog";
import { Skeleton } from "../../../components/ui/skeleton";
import { useChatVersions } from "../../../hooks/serverQueries";
import { formatDate, formatRelative, formatSize, sessionTitle } from "../../../lib/format";
import { memberText } from "../../../lib/stored";

function VersionItem({ version: v, last, onShow }: { version: ChatVersion; last: boolean; onShow: () => void }) {
  return (
    <li className="flex items-center gap-3 px-4 py-2.5 text-[0.8125rem]">
      <div className="flex min-w-0 flex-1 flex-col">
        <span className="font-medium">{last ? "La última" : "Anterior"}</span>
        <span className="text-xs text-muted-foreground">
          {formatRelative(v.pushedAt)} (<time dateTime={v.pushedAt}>{formatDate(v.pushedAt)}</time>) · por {memberText(v.by)} · {formatSize(v.size)}
          {v.withMemory && " · con la memoria del proyecto"}
        </span>
      </div>
      <Button size="sm" onClick={onShow} aria-label={last ? "Ver la última versión" : `Ver la versión subida ${formatRelative(v.pushedAt)}`}><Eye aria-hidden="true" /> Ver</Button>
    </li>
  );
}

/** Las versiones guardadas de una conversación, la última primero: solo se miran (y se lee su chat). */
export function ChatVersionsDialog({ chat, onShow, onClose }: { chat: StoredChatRef; onShow: (n: number) => void; onClose: () => void }) {
  const { data, error, loading } = useChatVersions(chat);
  return (
    <Dialog open>
      <DialogContent title="Versiones guardadas" onEscape={onClose} description={data && `«${sessionTitle(data.chat.title)}»`}>
        <ErrorNote message={error} todo="cierra este aviso y vuelve a intentarlo." />
        {loading && <div role="status" aria-label="Mirando las versiones…" className="flex flex-col gap-2"><Skeleton className="h-12" /><Skeleton className="h-12" /></div>}
        {data && (
          <Card><ol aria-label="Versiones" className="divide-y divide-border">
            {data.versions.map((v, i) => <VersionItem key={v.n} version={v} last={i === 0} onShow={() => onShow(v.n)} />)}
          </ol></Card>
        )}
        <DialogFooter><Button variant="primary" onClick={onClose} autoFocus data-autofocus>Cerrar</Button></DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
