import { accountLabel } from "../../lib/accounts";
import { useBridge } from "../../bridge/context";
import { SelectField } from "../../components/fields";
import { useLoad } from "../../hooks/useLoad";
import { usable } from "../../hooks/useToolAccount";

interface Props {
  tool: string;
  account: string;
  onChange: (tool: string, account: string) => void;
}

/** Herramienta y cuenta de destino. "" = lo que diga el paquete / la cuenta predeterminada. */
export function ImportTarget({ tool, account, onChange }: Props) {
  const bridge = useBridge();
  const tools = useLoad(() => bridge.Tools(), "tools");
  const current = tools.data?.find((t) => t.id === tool);
  const accounts = useLoad(() => (current?.caps.accounts ? bridge.Accounts(tool) : Promise.resolve([])), `acc:${tool}:${current?.caps.accounts}`);
  const toolOptions = [
    { value: "", label: "La que diga el archivo" },
    ...(tools.data ?? []).map((t) => ({ value: t.id, label: `${t.name || t.id}${t.experimental ? " · experimental" : ""}`, disabled: !usable(t, "import") })),
  ];
  const accountOptions = [{ value: "", label: "La principal" }, ...(accounts.data ?? []).map((a) => ({ value: a.name, label: accountLabel(a) }))];
  return (
    <div className="toolbar">
      <SelectField label="Herramienta" value={tool} onChange={(t) => onChange(t, "")} options={toolOptions} />
      {tool && (accounts.data?.length ?? 0) > 0 && (
        <SelectField label="Cuenta" value={account} onChange={(a) => onChange(tool, a)} options={accountOptions} />
      )}
    </div>
  );
}
