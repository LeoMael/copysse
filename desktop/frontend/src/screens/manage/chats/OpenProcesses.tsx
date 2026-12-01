import type { AgentProcess } from "../../../bridge/chatTypes";
import { SectionHeader } from "../../../components/shell/SectionHeader";
import { ToolIcon } from "../../../components/tool/ToolIcon";
import { Badge } from "../../../components/ui/badge";
import { Card } from "../../../components/ui/card";
import { useTools } from "../../../hooks/queries";
import { formatRelative } from "../../../lib/format";
import { toolNameIn } from "../../../lib/tools";

/** Agentes abiertos en este equipo cuya conversación no se sabe. Solo se enseñan. */
export function OpenProcesses({ processes }: { processes: AgentProcess[] }) {
  const tools = useTools().data;
  if (processes.length === 0) return null;
  return (
    <section aria-label="Abiertos sin conversación conocida" className="flex shrink-0 flex-col gap-2">
      <SectionHeader title="Abiertos sin conversación conocida" description="Están en marcha en este equipo, pero no se sabe con qué conversación: quizá aún no la han guardado." />
      <Card><ul className="divide-y divide-border">
        {processes.map((p) => (
          <li key={`${p.tool}/${p.pid}`} className="flex items-center gap-3 px-4 py-2.5">
            <ToolIcon tool={p.tool} size="sm" />
            <span className="flex min-w-0 flex-1 flex-col">
              <span className="truncate text-sm font-medium">{toolNameIn(tools, p.tool)}</span>
              <span className="truncate text-xs text-muted-foreground" title={p.cwd}>{[p.cwd, p.started && `desde ${formatRelative(p.started)}`, p.pid > 0 && `proceso ${p.pid}`].filter(Boolean).join(" · ")}</span>
            </span>
            <Badge tone="warn">Abierto ahora</Badge>
          </li>
        ))}
      </ul></Card>
    </section>
  );
}
