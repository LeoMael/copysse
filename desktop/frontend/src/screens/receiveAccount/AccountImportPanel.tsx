import { Download } from "lucide-react";
import { useId, useRef, useState } from "react";
import { PasswordField } from "../../components/form/PasswordField";
import { FlowSection } from "../../components/flow/FlowSection";
import { OpDialog } from "../../components/op/OpDialog";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import { useAccountChoice } from "../../hooks/useAccountChoice";
import { useOperation } from "../../hooks/useOperation";
import { takeSecret } from "../../lib/secret";
import { toolName } from "../../lib/tools";
import { NEXT_SECTIONS } from "../importFile/fileKind";
import { ImportAside } from "../importFile/ImportAside";
import { ReceiveAccountDone } from "./ReceiveAccountDone";
import { TargetSection, type Target } from "./TargetSection";
import { TargetSummaryShort } from "./TargetSummary";

interface Props {
  path: string;
  /** Herramienta de destino ya elegida (p. ej., desde Gestión → Cuentas; solo cuenta si se elige la cuenta a mano). */
  tool?: string;
  /** Cuenta de destino ya elegida (p. ej., desde Gestión → Cuentas): se abre «Elegir la cuenta». */
  account?: string;
  onHome: { label: string; run: () => void };
}

const [PASS_TITLE] = NEXT_SECTIONS.account;

/**
 * Apartados 2 y 3 de traer una cuenta de un archivo: la frase de paso y en qué cuenta se instala (por omisión «Según el
 * archivo»: tool y account "", el backend elige y pregunta si hace falta). La frase se lee al enviar y se borra.
 */
export function AccountImportPanel({ path, tool, account, onHome }: Props) {
  const choice = useAccountChoice("auth", { tool, account });
  const op = useOperation();
  const pass = useRef<HTMLInputElement>(null);
  const formId = useId();
  const [target, setTarget] = useState<Target>(account ? "pick" : "file");
  const picked = target === "pick" && choice.tool ? choice.tool : undefined;
  const busy = op.state.phase === "starting" || op.state.phase === "running";
  const install = () => {
    const passphrase = takeSecret(pass);
    const [t, acc] = picked ? [picked.id, choice.account] : ["", ""];
    void op.run((b) => b.StartAuthImport(path, t, acc, passphrase));
  };
  if (op.state.phase === "done") {
    const dest = picked ? { tool: picked.id, toolName: toolName(picked.id, picked.name), account: choice.account } : null;
    return <ReceiveAccountDone dest={dest} result={op.state.result} onHome={onHome.run} homeLabel={onHome.label} />;
  }
  return (
    <>
      <form id={formId} aria-label="Instalar la cuenta" onSubmit={(e) => { e.preventDefault(); install(); }}>
        <FlowSection n={2} title={PASS_TITLE!} status="active" description="La que escribiste al crear el archivo en el otro equipo.">
          <PasswordField label="Frase de paso" inputRef={pass} autoFocus hint="No necesitas navegador ni iniciar sesión: solo esta frase." />
        </FlowSection>
      </form>
      <TargetSection n={3} target={target} onTarget={setTarget} choice={choice} />
      <ActionBar hint="Antes de instalar verás un resumen y podrás cancelar.">
        <Button type="submit" form={formId} variant="primary" disabled={busy || (target === "pick" && !picked)}><Download aria-hidden="true" /> Instalar mi cuenta</Button>
      </ActionBar>
      <ImportAside path={path} kind="account" extra={[{ label: "Se instala en", value: <TargetSummaryShort target={target} choice={choice} /> }]} />
      {/* Fuera del formulario: los eventos de React cruzan los portales y un submit del diálogo lo enviaría. */}
      <OpDialog title="Traer mi cuenta" op={op} inlineDone />
    </>
  );
}
