import type { Account } from "../../bridge/types";
import { SelectField } from "../../components/fields";
import { Badge } from "../../components/ui/badge";
import { accountLabel, accountStatus } from "../../lib/accounts";

interface Props {
  accounts: Account[];
  value: string;
  onChange: (name: string) => void;
  toolName: string;
}

function label(a: Account): string {
  return `${accountLabel(a)}${a.main ? " (principal)" : ""}`;
}

/** La cuenta que se lleva: la principal ya elegida; si solo hay una, solo se muestra. */
export function AccountPicker({ accounts, value, onChange, toolName }: Props) {
  const current = accounts.find((a) => a.name === value);
  if (accounts.length <= 1) {
    const st = current ? accountStatus(current) : null;
    return (
      <div className="flex items-center justify-between gap-3" role="group" aria-label="Cuenta">
        <div className="flex flex-col">
          <span className="text-sm font-medium">{current ? label(current) : `La cuenta de ${toolName} de este equipo`}</span>
          {current && <span className="text-[13px] text-muted-foreground">Se abre con <code>{current.command}</code></span>}
        </div>
        {st && <Badge tone={st.tone === "muted" ? "neutral" : st.tone}>{st.label}</Badge>}
      </div>
    );
  }
  return (
    <SelectField label="Cuenta" hideLabel value={value} onChange={onChange}
      options={accounts.map((a) => ({ value: a.name, label: `${label(a)} · ${a.command}`, hint: accountStatus(a).label }))} />
  );
}
