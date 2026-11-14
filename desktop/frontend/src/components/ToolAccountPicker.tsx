import type { Caps } from "../bridge/types";
import { usable, type ToolAccount } from "../hooks/useToolAccount";
import { accountLabel } from "../lib/accounts";
import { ExperimentalBadge } from "./ExperimentalBadge";
import { SelectField } from "./fields";

function toolOption(t: ToolAccount["tools"][number], cap: keyof Caps) {
  const why = !t.detected ? " (no detectada)" : !t.caps[cap] ? " (no disponible)" : "";
  const version = t.version ? ` ${t.version}` : "";
  const exp = t.experimental ? " · experimental" : "";
  return { value: t.id, label: `${t.name || t.id}${version}${exp}${why}`, disabled: !usable(t, cap) };
}

/** Selectores de herramienta y cuenta, respetando las capacidades de cada herramienta. */
export function ToolAccountPicker({ ta, cap, withAccount = true }: { ta: ToolAccount; cap: keyof Caps; withAccount?: boolean }) {
  return (
    <>
      <SelectField label="Herramienta" value={ta.tool?.id ?? ""} onChange={ta.setTool}
        options={ta.tools.map((t) => toolOption(t, cap))} disabled={ta.tools.length === 0} />
      {ta.tool?.experimental && <ExperimentalBadge />}
      {withAccount && ta.accounts.length > 0 && (
        <SelectField label="Cuenta" value={ta.account} onChange={ta.setAccount}
          options={ta.accounts.map((a) => ({ value: a.name, label: a.email ? `${a.email} · ${a.command}` : accountLabel(a) }))} />
      )}
    </>
  );
}
