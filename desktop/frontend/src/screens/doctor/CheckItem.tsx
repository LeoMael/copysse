import { Wrench } from "lucide-react";
import type { Check } from "../../bridge/types";
import { LevelIcon } from "../../components/LineList";
import { Button } from "../../components/ui/button";

interface Props {
  check: Check;
  where: string;
  onFix: (fixId: string) => void;
  busy: boolean;
}

/** Texto del botón: el que da el backend según la clase de arreglo. */
function fixText(c: Check): string {
  return c.fixLabel || "Arreglar";
}

/** Una comprobación: icono de nivel (el nivel solo lo leen los lectores de pantalla), título y explicación. */
export function CheckItem({ check: c, where, onFix, busy }: Props) {
  return (
    <li className="flex items-start gap-3 px-4 py-3.5">
      <LevelIcon kind={c.level} className="mt-0.5 size-4.5" />
      <div className="flex min-w-0 flex-1 flex-col gap-0.5">
        <p className="text-sm font-medium leading-5">{c.title}</p>
        {c.detail && <p className="text-[13px] leading-5 text-muted-foreground">{c.detail}</p>}
        {where && <p className="text-xs text-muted-foreground/80">{where}</p>}
      </div>
      {c.fixId && (
        <Button size="sm" disabled={busy} onClick={() => onFix(c.fixId)} aria-label={`${fixText(c)}: ${c.title}`}>
          <Wrench aria-hidden="true" /> {fixText(c)}
        </Button>
      )}
    </li>
  );
}
