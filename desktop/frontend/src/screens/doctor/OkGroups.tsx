import type { Check } from "../../bridge/types";
import { ToolIcon } from "../../components/tool/ToolIcon";
import { Disclosure } from "../../components/ui/collapsible";
import { byTool } from "../../lib/checks";
import { countText } from "../../lib/format";
import { CheckItem } from "./CheckItem";
import { Card } from "../../components/ui/card";

/** Las comprobaciones correctas, plegadas por herramienta («Claude Code · 3 comprobaciones correctas»). */
export function OkGroups({ checks, nameOf }: { checks: Check[]; nameOf: (tool: string) => string }) {
  const groups = byTool(checks.filter((c) => c.level === "ok"));
  if (groups.length === 0) return null;
  return (
    <section className="flex flex-col gap-2" aria-label="Comprobaciones correctas">
      <h2 className="text-[0.8125rem] font-semibold">Comprobaciones correctas</h2>
      <Card className="flex flex-col divide-y divide-border px-4 py-1">
        {groups.map(([tool, list]) => (
          <Disclosure key={tool} className="py-2" label={
            <span className="inline-flex items-center gap-2">
              <ToolIcon tool={tool} name={nameOf(tool)} size="sm" />
              <span className="text-foreground">{nameOf(tool)}</span>{" "}
              <span>· {countText(list.length, "comprobación correcta", "comprobaciones correctas")}</span>
            </span>
          }>
            <ul className="-mx-4 divide-y divide-border border-t border-border">{list.map((c) => <CheckItem key={c.id} check={c} onFix={() => {}} busy />)}</ul>
          </Disclosure>
        ))}
      </Card>
    </section>
  );
}
