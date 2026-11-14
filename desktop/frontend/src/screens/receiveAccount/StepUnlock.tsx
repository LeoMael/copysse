import { useRef } from "react";
import { ChoiceCard } from "../../components/ChoiceCard";
import { PasswordField } from "../../components/fields";
import { ToolAccountPicker } from "../../components/ToolAccountPicker";
import type { Operation } from "../../hooks/useOperation";
import type { ToolAccount } from "../../hooks/useToolAccount";
import { takeSecret } from "../../lib/secret";

interface Props {
  path: string;
  ta: ToolAccount;
  op: Operation;
  /** false = "Según el archivo" (tool y account ""); true = la herramienta y la cuenta elegidas. */
  override: boolean;
  onOverride: (v: boolean) => void;
}

/** Frase de paso y cuenta de destino. La frase se lee al enviar y el campo se borra. */
export function StepUnlock({ path, ta, op, override, onOverride }: Props) {
  const pass = useRef<HTMLInputElement>(null);
  const tool = ta.tool?.id ?? "";
  const submit = () => {
    const passphrase = takeSecret(pass);
    const [t, account] = override ? [tool, ta.account] : ["", ""];
    void op.run((b) => b.StartAuthImport(path, t, account, passphrase));
  };
  return (
    <form className="stack" aria-label="Frase de paso y destino" onSubmit={(e) => { e.preventDefault(); submit(); }}>
      <PasswordField label="Frase de paso" inputRef={pass} hint="La que escribiste al crear el archivo en el otro equipo." />
      <div className="choices" role="radiogroup" aria-label="Dónde se instala">
        <ChoiceCard name="dest" value="file" checked={!override} onSelect={() => onOverride(false)} title="Según el archivo" recommended>
          En la misma herramienta y cuenta que el archivo; si esa cuenta no existe aquí, en la principal.
        </ChoiceCard>
        <ChoiceCard name="dest" value="pick" checked={override} onSelect={() => onOverride(true)} title="Elegir la cuenta">
          Para instalarla en otra cuenta de este equipo.
        </ChoiceCard>
      </div>
      {override && <div className="toolbar"><ToolAccountPicker ta={ta} cap="auth" /></div>}
      <p className="muted">Antes de instalar verás un resumen y tendrás que confirmarlo.</p>
      <div className="actions actions-start">
        <button type="submit" className="btn btn-primary" disabled={(override && !tool) || op.state.phase !== "idle"}>Instalar en este equipo</button>
      </div>
    </form>
  );
}
