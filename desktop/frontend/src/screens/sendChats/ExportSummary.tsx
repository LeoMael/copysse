import type { Session } from "../../bridge/types";
import { SessionTitles } from "../../components/SessionTitles";
import { Button } from "../../components/ui/button";
import { conversationsText } from "../../lib/format";
import { totalSize } from "./chatsForm";

const SHOWN = 3;

interface Props {
  chosen: Session[];
  /** Cuenta y herramienta, como se ven en el selector. */
  from: string;
  onEdit: () => void;
}

/** Lo que vas a llevar: cuántas, cuánto ocupan, de qué cuenta y sus títulos (las primeras). */
export function ExportSummary({ chosen, from, onEdit }: Props) {
  return (
    <div className="flex flex-col gap-3">
      <div className="flex items-start justify-between gap-3">
        <div className="flex flex-col">
          <p className="text-sm font-semibold">{conversationsText(chosen.length)} · {totalSize(chosen)}</p>
          <p className="text-[13px] text-muted-foreground">De {from}</p>
        </div>
        <Button size="sm" variant="ghost" className="text-primary-text" onClick={onEdit}>Cambiar</Button>
      </div>
      <SessionTitles sessions={chosen} shown={SHOWN} />
    </div>
  );
}
