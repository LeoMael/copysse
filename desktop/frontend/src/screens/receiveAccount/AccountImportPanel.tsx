import { Download, KeyRound } from "lucide-react";
import { useRef, useState } from "react";
import type { Line } from "../../bridge/types";
import { PasswordField, SelectField } from "../../components/fields";
import { OpDialog } from "../../components/op/OpDialog";
import { Button } from "../../components/ui/button";
import { Card, CardContent, CardFooter } from "../../components/ui/card";
import { Disclosure } from "../../components/ui/collapsible";
import { useOperation } from "../../hooks/useOperation";
import { useToolAccount } from "../../hooks/useToolAccount";
import { accountLabel } from "../../lib/accounts";
import { takeSecret } from "../../lib/secret";
import { SetupNotice } from "../setup/SetupNotice";
import { ReceiveAccountDone } from "./ReceiveAccountDone";

interface Props {
  path: string;
  /** La herramienta de la barra superior (solo cuenta si se elige la cuenta a mano). */
  tool: string;
  /** Cuenta de destino ya elegida (p. ej., desde Mis cuentas): se abre «Elegir la cuenta». */
  account?: string;
  detail: Line[];
  onHome: { label: string; run: () => void };
}

/**
 * Frase de paso y, plegado, en qué cuenta instalarla. Por omisión «según el archivo» (tool y account ""):
 * el backend elige y pregunta si hace falta (reemplazar o agregar). La frase se lee al enviar y se borra.
 */
export function AccountImportPanel({ path, tool, account, detail, onHome }: Props) {
  const ta = useToolAccount("auth", { tool, account, prefer: "main" });
  const op = useOperation();
  const pass = useRef<HTMLInputElement>(null);
  const [override, setOverride] = useState(Boolean(account));
  const toolId = ta.tool?.id ?? "";
  const busy = op.state.phase === "starting" || op.state.phase === "running";
  const install = () => {
    const passphrase = takeSecret(pass);
    const [t, acc] = override && toolId ? [toolId, ta.account] : ["", ""];
    void op.run((b) => b.StartAuthImport(path, t, acc, passphrase));
  };
  if (op.state.phase === "done") {
    const dest = override && toolId ? { tool: toolId, toolName: ta.tool?.name ?? toolId, account: ta.account } : null;
    return <ReceiveAccountDone dest={dest} result={op.state.result} onHome={onHome.run} homeLabel={onHome.label} />;
  }
  return (
    <>
      <SetupNotice />
      <form aria-label="Instalar la cuenta" onSubmit={(e) => { e.preventDefault(); install(); }}>
      <Card>
        <CardContent>
          <div className="flex items-start gap-3">
            <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary-soft text-primary-soft-foreground"><KeyRound className="size-4.5" aria-hidden="true" /></span>
            <div className="flex flex-col"><p className="text-sm font-semibold">Archivo de cuenta cifrado</p><p className="text-[13px] text-muted-foreground">{detail.map((l) => l.text).join(" ") || "Se abre con la frase de paso que elegiste."}</p></div>
          </div>
          <PasswordField label="Frase de paso" inputRef={pass} autoFocus hint="La que escribiste al crear el archivo en el otro equipo." />
          <Disclosure label="Elegir en qué cuenta se instala" open={override} onOpenChange={setOverride}>
            {ta.accounts.length > 0
              ? <SelectField label="Cuenta" value={ta.account} onChange={ta.setAccount}
                  options={ta.accounts.map((a) => ({ value: a.name, label: a.email ? `${a.email} · ${a.command}` : accountLabel(a) }))} />
              : <p className="text-[13px] text-muted-foreground">Se instala en la cuenta principal de {ta.selected?.name ?? "la herramienta"}.</p>}
            <p className="mt-2 text-xs text-muted-foreground">Si lo dejas plegado, se instala en la cuenta que dice el archivo (o en la principal).</p>
          </Disclosure>
        </CardContent>
        <CardFooter>
          <p className="mr-auto text-xs text-muted-foreground">Antes de instalar verás un resumen.</p>
          <Button type="submit" variant="primary" disabled={busy || (override && !toolId)}><Download aria-hidden="true" /> Instalar</Button>
        </CardFooter>
      </Card>
      </form>
      {/* Fuera del formulario: los eventos de React cruzan los portales y un submit del diálogo lo enviaría. */}
      <OpDialog title="Traer mi cuenta" op={op} inlineDone />
    </>
  );
}
