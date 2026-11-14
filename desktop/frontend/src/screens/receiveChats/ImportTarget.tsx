import { SelectField } from "../../components/fields";
import { useAccounts, useTools } from "../../hooks/queries";
import { usable } from "../../hooks/useToolAccount";
import { accountLabel } from "../../lib/accounts";

interface Props {
  tool: string;
  account: string;
  onChange: (tool: string, account: string) => void;
}

// Radix Select no admite el valor "": "lo que diga el archivo" va con un id propio.
const FROM_FILE = "__file";
const MAIN = "__main";

/** Herramienta y cuenta de destino. "" = lo que diga el paquete / la cuenta principal. */
export function ImportTarget({ tool, account, onChange }: Props) {
  const tools = useTools().data ?? [];
  const current = tools.find((t) => t.id === tool);
  const accounts = useAccounts(tool, current?.caps.accounts ?? false).data ?? [];
  const toolOptions = [
    { value: FROM_FILE, label: "La que diga el archivo" },
    ...tools.map((t) => ({ value: t.id, label: `${t.name || t.id}${t.experimental ? " · experimental" : ""}`, disabled: !usable(t, "import") })),
  ];
  const accountOptions = [{ value: MAIN, label: "La principal" }, ...accounts.map((a) => ({ value: a.name, label: accountLabel(a) }))];
  return (
    <div className="grid gap-3 sm:grid-cols-2">
      <SelectField label="Herramienta de destino" value={tool || FROM_FILE} onChange={(t) => onChange(t === FROM_FILE ? "" : t, "")} options={toolOptions} />
      {tool && accounts.length > 0 && (
        <SelectField label="Cuenta de destino" value={account || MAIN} onChange={(a) => onChange(tool, a === MAIN ? "" : a)} options={accountOptions} />
      )}
    </div>
  );
}
