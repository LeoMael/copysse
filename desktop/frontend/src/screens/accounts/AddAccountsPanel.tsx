import { UserPlus } from "lucide-react";
import { useState } from "react";
import type { Account, Tool } from "../../bridge/types";
import { TextField } from "../../components/form/TextField";
import { OpDialog } from "../../components/op/OpDialog";
import { Badge } from "../../components/ui/badge";
import { Button } from "../../components/ui/button";
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from "../../components/ui/card";
import { Disclosure } from "../../components/ui/collapsible";
import { useProvisionItems } from "../../hooks/queries";
import { useOperation } from "../../hooks/useOperation";
import { defaultCommand, previewAccounts } from "../../lib/accounts";
import { toolName as nameOf } from "../../lib/tools";
import { SetupNotice } from "../setup/SetupNotice";
import { AccountsCreated } from "./AccountsCreated";
import { AddToolPicker } from "./AddToolPicker";
import { CountStepper } from "./CountStepper";

interface Props {
  tools: Tool[];
  initialTool: string;
  accounts: Account[];
  onClose: () => void;
}

const NAME_HINT = "Minúsculas, números y guiones. Vacío: el siguiente número libre.";

/**
 * «Añadir cuentas» en línea: elige la herramienta ahí mismo, cuántas cuentas (1–10, por omisión 1)
 * y una sola confirmación. Con una sola cuenta se le puede dar un nombre propio (plegado).
 */
export function AddAccountsPanel({ tools, initialTool, accounts, onClose }: Props) {
  const [tool, setTool] = useState(tools.some((t) => t.id === initialTool) ? initialTool : (tools[0]?.id ?? ""));
  const [count, setCount] = useState(1);
  const [name, setName] = useState("");
  const current = tools.find((t) => t.id === tool) ?? tools[0];
  const toolId = current?.id ?? "";
  const items = useProvisionItems(toolId);
  const op = useOperation();
  const custom = count === 1 && name.trim() !== "";
  const preview = custom ? [{ name: name.trim(), command: defaultCommand(toolId, name.trim()) }] : previewAccounts(toolId, accounts.filter((a) => a.tool === toolId), count);
  const create = () => op.run((b) => custom
    ? b.StartAddAccount({ tool: toolId, name: name.trim(), command: "", copy: items.data?.defaults ?? [] })
    : b.StartAddAccounts(toolId, count));
  if (op.state.phase === "done") return <AccountsCreated count={count} lines={op.state.result} onClose={onClose} />;
  return (
    <Card aria-label="Añadir cuentas" role="region">
      <CardHeader>
        <CardTitle>Añadir cuentas</CardTitle>
        <CardDescription>
          {toolId === "agy" ? "Cada cuenta adicional tiene su propio inicio de sesión de Google y carpeta aislada." : "Cada una con su comando y la configuración de la principal."}
        </CardDescription>
      </CardHeader>
      <CardContent>
        {tools.length > 1 && <AddToolPicker tools={tools} value={toolId} onChange={(id) => { setTool(id); setName(""); }} />}
        <div className="flex flex-wrap items-center justify-between gap-x-6 gap-y-3 rounded-md bg-surface-muted/60 px-3 py-2.5">
          <div className="flex min-w-0 flex-col gap-1.5">
            <p className="text-[0.8125rem] font-medium">¿Cuántas cuentas nuevas de {nameOf(toolId, current?.name)}?</p>
            <ul className="flex flex-wrap gap-1.5" aria-label="Nombres de las cuentas nuevas">
              {preview.map((p) => <li key={p.name}><Badge tone="accent" className="font-mono">{p.command}</Badge></li>)}
            </ul>
          </div>
          <CountStepper value={count} onChange={setCount} />
        </div>
        {count === 1 && (
          <Disclosure label="Ponerle un nombre propio">
            <TextField label="Nombre de la cuenta (opcional)" value={name} onChange={setName} placeholder="p. ej., trabajo" hint={NAME_HINT} />
          </Disclosure>
        )}
        <SetupNotice />
      </CardContent>
      <CardFooter>
        <Button onClick={onClose}>Cancelar</Button>
        <Button variant="primary" onClick={() => void create()} disabled={!toolId || op.state.phase !== "idle"}>
          <UserPlus aria-hidden="true" /> {count === 1 ? "Crear la cuenta" : `Crear ${count} cuentas`}
        </Button>
      </CardFooter>
      <OpDialog title="Añadir cuentas" op={op} inlineDone />
    </Card>
  );
}
