import { Wrench } from "lucide-react";
import type { Check } from "../../bridge/types";
import { LevelIcon } from "../../components/LineList";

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
    <li className={`check-item check-${c.level}`}>
      <LevelIcon kind={c.level} size={20} />
      <div className="check-body">
        <p className="check-title">{c.title}</p>
        {c.detail && <p className="check-detail">{c.detail}</p>}
        {where && <p className="hint">{where}</p>}
      </div>
      {c.fixId && (
        <button type="button" className="btn btn-small" disabled={busy} onClick={() => onFix(c.fixId)} aria-label={`${fixText(c)}: ${c.title}`}>
          <Wrench size={14} aria-hidden="true" /> {fixText(c)}
        </button>
      )}
    </li>
  );
}
