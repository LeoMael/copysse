import { Wrench } from "lucide-react";
import type { Check } from "../../bridge/types";
import { LevelIcon } from "../../components/lines/LevelIcon";
import { Button } from "../../components/ui/button";
import { cn } from "../../lib/cn";
import { CheckPlace } from "./CheckPlace";

interface Props {
  check: Check;
  /** Nombre visible de su herramienta (o "copysse"); sin él no se dice de qué es (p. ej., ya agrupada). */
  toolName?: string;
  onFix: (fixId: string) => void;
  busy: boolean;
}

const HALO: Record<Check["level"], string> = {
  ok: "bg-success-soft",
  info: "bg-surface-muted",
  warn: "bg-warning-soft",
  error: "bg-danger-soft",
};

/** Una comprobación: icono de nivel (el nivel solo lo leen los lectores de pantalla), título, explicación y arreglo. */
export function CheckItem({ check: c, toolName, onFix, busy }: Props) {
  const fixText = c.fixLabel || "Arreglar";
  return (
    <li className="flex flex-wrap items-start gap-x-3 gap-y-2 px-4 py-3.5">
      <span className={cn("flex size-7 shrink-0 items-center justify-center rounded-full", HALO[c.level])}>
        <LevelIcon kind={c.level} className="size-4" />
      </span>
      <div className="flex min-w-0 flex-1 basis-52 flex-col gap-0.5 pt-0.5">
        <p className="text-sm font-medium leading-5">{c.title}</p>
        {c.detail && <p className="text-[0.8125rem] leading-5 text-muted-foreground">{c.detail}</p>}
        {toolName && <CheckPlace tool={c.tool} name={toolName} account={c.account} />}
      </div>
      {c.fixId && (
        <Button size="sm" className="ml-auto" disabled={busy} onClick={() => onFix(c.fixId)} aria-label={`${fixText}: ${c.title}`}>
          <Wrench aria-hidden="true" /> {fixText}
        </Button>
      )}
    </li>
  );
}
