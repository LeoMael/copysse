import { Share2 } from "lucide-react";
import { useState } from "react";
import type { PushReq } from "../../../bridge/serverTypes";
import { Callout } from "../../../components/Callout";
import { ErrorNote } from "../../../components/ErrorNote";
import { CheckField } from "../../../components/form/CheckField";
import { LineList } from "../../../components/LineList";
import { Button } from "../../../components/ui/button";
import { Card } from "../../../components/ui/card";
import { Dialog, DialogContent, DialogFooter } from "../../../components/ui/dialog";
import { Skeleton } from "../../../components/ui/skeleton";
import { usePushPreview } from "../../../hooks/serverQueries";
import { conversationsText } from "../../../lib/format";
import { PreviewChatItem } from "./PreviewChatItem";

interface Props {
  /** Lo que se va a compartir (sin la memoria: se elige aquí). */
  req: PushReq;
  toolName: string;
  onShare: (withMemory: boolean) => void;
  onCancel: () => void;
}

const MEMORY_HINT = "Tus instrucciones del agente (CLAUDE.md, AGENTS.md) y lo que recuerda de cada proyecto son tuyos: todas las personas del grupo podrán leerlos. Antes de subir te lo volveremos a preguntar.";

/**
 * Antes de subir a un grupo, lo que verá: cada conversación con cómo empieza y sus posibles secretos, los avisos
 * (rutas de este equipo, la cuenta) y la casilla de la memoria. Las confirmaciones de peligro llegan después.
 */
export function TeamPushDialog({ req, toolName, onShare, onCancel }: Props) {
  const [withMemory, setWithMemory] = useState(false);
  const preview = usePushPreview({ ...req, withMemory });
  const chats = preview.data?.chats ?? [];
  return (
    <Dialog open>
      <DialogContent title={`Compartir con el grupo ${req.team}`} size="lg" onEscape={onCancel}
        description="Mira qué van a poder leer las personas del grupo antes de subirlo. Lo que bajen ya no se puede retirar.">
        <ErrorNote message={preview.error} todo="cierra este aviso y vuelve a intentarlo; si sigue, revisa el grupo en Grupos." />
        {preview.loading && <div role="status" aria-label="Revisando qué se va a compartir…" className="flex flex-col gap-2"><Skeleton className="h-16" /><Skeleton className="h-16" /></div>}
        {preview.data && chats.length === 0 && <Callout tone="ok">No hay nada que subir: todo está al día en el grupo.</Callout>}
        {chats.length > 0 && (
          <Card><ul aria-label="Lo que verá el grupo" className="divide-y divide-border">
            {chats.map((c) => <PreviewChatItem key={`${c.tool}/${c.id}`} chat={c} toolName={toolName} />)}
          </ul></Card>
        )}
        {preview.data && preview.data.notes.length > 0 && <LineList lines={preview.data.notes} label="Qué se comparte" />}
        {preview.data && <LineList lines={preview.data.warnings} label="Avisos" />}
        <CheckField label="Subir también mis instrucciones del agente y la memoria de cada proyecto" checked={withMemory} onChange={setWithMemory} hint={MEMORY_HINT} />
        {withMemory && <Callout tone="danger">Con la memoria: el grupo podrá leer tus instrucciones del agente y lo que recuerda de cada proyecto.</Callout>}
        <DialogFooter>
          <Button onClick={onCancel} data-autofocus>Cancelar</Button>
          <Button variant="primary" disabled={chats.length === 0 || preview.fetching} onClick={() => onShare(withMemory)}>
            <Share2 aria-hidden="true" /> Compartir {conversationsText(chats.length)}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
