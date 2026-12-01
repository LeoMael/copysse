import type { Account, Tool } from "../../bridge/types";
import { ToolIcon } from "../../components/tool/ToolIcon";
import { Segment, Segmented } from "../../components/ui/segmented";
import { toolName } from "../../lib/tools";

interface Props {
  tools: Tool[];
  accounts: Account[];
  /** "all" o el id de una herramienta. */
  filter: string;
  onFilter: (id: string) => void;
}

function Count({ n }: { n: number }) {
  return <span className="text-xs tabular-nums text-muted-foreground">{n}</span>;
}

/** Filtro rápido de Gestión → Cuentas: todas o las de una herramienta, con cuántas cuentas tiene cada una. */
export function ToolFilter({ tools, accounts, filter, onFilter }: Props) {
  const countOf = (id: string) => accounts.filter((a) => a.tool === id).length;
  const total = tools.reduce((n, t) => n + countOf(t.id), 0);
  return (
    <Segmented label="Filtrar por herramienta">
      <Segment active={filter === "all"} onClick={() => onFilter("all")}>Todas <Count n={total} /></Segment>
      {tools.map((t) => (
        <Segment key={t.id} active={filter === t.id} onClick={() => onFilter(t.id)}>
          <ToolIcon tool={t.id} name={t.name} size="sm" className="-ml-1" />{toolName(t.id, t.name)} <Count n={countOf(t.id)} />
        </Segment>
      ))}
    </Segmented>
  );
}
