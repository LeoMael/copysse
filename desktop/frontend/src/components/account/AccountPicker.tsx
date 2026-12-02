import { useId, type ReactNode } from "react";
import type { Tool } from "../../bridge/types";
import { findOption, parseRefKey, refKey, type AccountGroup, type AccountOption, type AccountRef } from "../../lib/accountChoice";
import { cn } from "../../lib/cn";
import { toolName } from "../../lib/tools";
import { ToolLabel } from "../tool/ToolLabel";
import { AccountChip, OptionName } from "./AccountChip";
import { Hint, Label } from "../ui/input";
import { Select, SelectContent, SelectGroup, SelectItem, SelectLabel, SelectTrigger, SelectValue } from "../ui/select";

export interface AccountPickerProps {
  /** Las cuentas por herramienta (useAccountChoice). */
  groups: AccountGroup[];
  value: AccountRef | null;
  onChange: (ref: AccountRef) => void;
  label?: string;
  /** Etiqueta solo para lectores de pantalla (p. ej., si ya hay un título encima). */
  hideLabel?: boolean;
  hint?: ReactNode;
  className?: string;
}

/** Solo hay una cuenta posible: se muestra (no se elige), con el mismo aspecto que el campo. */
function OnlyAccount({ option, tool, labelledBy }: { option: AccountOption; tool: Tool; labelledBy: string }) {
  return (
    <div role="group" aria-labelledby={labelledBy} className="flex h-9 items-center justify-between gap-3 rounded-md border border-border bg-surface-muted/60 px-3 text-sm">
      <AccountChip option={option} tool={tool} />
      {option.hint && <span className="shrink-0 text-xs text-muted-foreground">{option.hint}</span>}
    </div>
  );
}

function Options({ groups }: { groups: AccountGroup[] }) {
  const multi = groups.length > 1;
  const items = (g: AccountGroup) => g.options.map((o) => (
    <SelectItem key={refKey(o.ref)} value={refKey(o.ref)} hint={o.hint} textValue={o.label}>
      <OptionName option={o} />
      {multi && <span className="sr-only">, {toolName(g.tool.id, g.tool.name)}</span>}
    </SelectItem>
  ));
  if (!multi) return <>{groups[0] && items(groups[0])}</>;
  return groups.map((g) => (
    <SelectGroup key={g.tool.id} className="not-first:mt-1 not-first:border-t not-first:border-border not-first:pt-1">
      <SelectLabel className="py-1.5"><ToolLabel tool={g.tool} size="sm" /></SelectLabel>
      {items(g)}
    </SelectGroup>
  ));
}

/**
 * Elegir una cuenta de cualquier herramienta: todas las cuentas de las herramientas detectadas, agrupadas
 * por herramienta. Devuelve herramienta y cuenta a la vez ({tool, account}). Con una sola herramienta no
 * hay grupos; con una sola cuenta, solo se muestra.
 */
export function AccountPicker({ groups, value, onChange, label = "Cuenta", hideLabel, hint, className }: AccountPickerProps) {
  const id = useId();
  const current = findOption(groups, value);
  const tool = groups.find((g) => g.tool.id === current?.ref.tool)?.tool;
  const total = groups.reduce((n, g) => n + g.options.length, 0);
  if (!current || !tool) return null;
  return (
    <div className={cn("flex min-w-0 flex-col gap-1.5", className)}>
      <Label id={`${id}-l`} className={hideLabel ? "sr-only" : undefined}>{label}</Label>
      {total <= 1 ? <OnlyAccount option={current} tool={tool} labelledBy={`${id}-l`} /> : (
        <Select value={refKey(current.ref)} onValueChange={(k) => onChange(parseRefKey(k))}>
          <SelectTrigger aria-labelledby={`${id}-l`} aria-describedby={hint ? `${id}-h` : undefined}>
            <SelectValue><AccountChip option={current} tool={tool} showTool={groups.length > 1} /></SelectValue>
          </SelectTrigger>
          <SelectContent><Options groups={groups} /></SelectContent>
        </Select>
      )}
      {hint && <Hint id={`${id}-h`}>{hint}</Hint>}
    </div>
  );
}
