import { ShieldAlert } from "lucide-react";
import type { PreviewChat } from "../../../bridge/teamTypes";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Badge } from "../../../components/ui/badge";
import { countText, formatRelative, formatSize, sessionTitle } from "../../../lib/format";

/**
 * Una conversación tal como la verá el grupo: título, proyecto, tamaño, cuándo cambió, cómo empieza y, si los
 * hay, sus posibles secretos (solo el tipo y el recuento; el valor nunca llega a la app).
 */
export function PreviewChatItem({ chat: c, toolName }: { chat: PreviewChat; toolName: string }) {
  const title = sessionTitle(c.title);
  const meta = [c.project && `proyecto ${c.project}`, formatSize(c.size), c.modified && `cambió ${formatRelative(c.modified)}`, c.statusLabel]
    .filter(Boolean).join(" · ");
  return (
    <li className="flex flex-col gap-1.5 px-4 py-3">
      <div className="flex items-center gap-3">
        <ToolIcon tool={c.tool} name={toolName} size="sm" />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm font-medium">{title}</span>
          <span className="truncate text-xs text-muted-foreground"><span className="sr-only">{toolName} · </span>{meta}</span>
        </span>
        {c.secretLines > 0 && (
          <Badge tone="danger"><ShieldAlert aria-hidden="true" /> {countText(c.secretLines, "posible secreto", "posibles secretos")}</Badge>
        )}
      </div>
      {c.firstPrompt && <p className="line-clamp-2 pl-8 text-xs text-muted-foreground">Empieza: «{c.firstPrompt}»</p>}
      {c.secrets && (
        <p className="pl-8 text-xs text-danger">Posibles secretos: {c.secrets}. Nunca se muestra el valor: revisa esta conversación antes de compartirla.</p>
      )}
      {c.scrubbed && <p className="pl-8 text-xs text-muted-foreground">Se tapó antes de subirla: {c.scrubbed}.</p>}
      {c.keptMemory > 0 && <p className="pl-8 text-xs text-danger">Van tus instrucciones del agente y la memoria que guarda esta conversación.</p>}
      {c.unchecked && <p className="pl-8 text-xs text-danger">copysse no sabe revisar esta conversación: viaja tal cual, quizá con tus instrucciones o datos de tu cuenta.</p>}
    </li>
  );
}
