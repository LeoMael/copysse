import type { ExtItem } from "../../../bridge/extTypes";
import { EXT_TOOLS } from "../../../components/ext/extView";
import { useTools } from "../../../hooks/queries";
import { listText } from "../../../lib/format";
import { toolName } from "../../../lib/tools";

/** Lo que conviene saber de cada herramienta: cuál comparte las suyas y cuál copysse no gestiona. */
export function SkillsNotes({ items }: { items: ExtItem[] }) {
  const tools = useTools().data ?? [];
  const no = tools.filter((t) => !EXT_TOOLS.includes(t.id)).map((t) => toolName(t.id, t.name));
  const shared = items.some((x) => x.tool === "agy" && x.scope === "machine");
  if (no.length === 0 && !shared) return null;
  return (
    <ul aria-label="Notas" className="flex flex-col gap-1 text-[0.8125rem] text-muted-foreground">
      {no.length > 0 && <li><strong className="font-medium text-foreground">{listText(no, "y")}:</strong> copysse no puede ver, copiar ni borrar sus skills.</li>}
      {shared && <li><strong className="font-medium text-foreground">Antigravity:</strong> las «del equipo» son las de su cuenta principal; cada cuenta añadida tiene las suyas.</li>}
    </ul>
  );
}
