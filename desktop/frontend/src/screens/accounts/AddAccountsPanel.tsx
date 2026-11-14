import { Minus, Plus, UserPlus } from "lucide-react";
import { useState } from "react";
import type { Account } from "../../bridge/types";
import { Callout } from "../../components/Callout";
import { TextField } from "../../components/fields";
import { LineList } from "../../components/LineList";
import { OpDialog } from "../../components/op/OpDialog";
import { Badge } from "../../components/ui/badge";
import { Button } from "../../components/ui/button";
import { Card, CardContent, CardFooter } from "../../components/ui/card";
import { Disclosure } from "../../components/ui/collapsible";
import { useProvisionItems } from "../../hooks/queries";
import { useOperation } from "../../hooks/useOperation";
import { defaultCommand, previewAccounts } from "../../lib/accounts";
import { SetupNotice } from "../setup/SetupNotice";

export const MAX_ACCOUNTS = 10;

interface Props {
  tool: string;
  toolName: string;
  accounts: Account[];
  onClose: () => void;
}

function Stepper({ value, onChange }: { value: number; onChange: (n: number) => void }) {
  return (
    <div className="flex items-center gap-1" role="group" aria-label="Cuántas cuentas">
      <Button size="icon" aria-label="Una menos" disabled={value <= 1} onClick={() => onChange(value - 1)}><Minus aria-hidden="true" /></Button>
      <output className="w-10 text-center text-base font-semibold tabular-nums" aria-live="polite">{value}</output>
      <Button size="icon" aria-label="Una más" disabled={value >= MAX_ACCOUNTS} onClick={() => onChange(value + 1)}><Plus aria-hidden="true" /></Button>
    </div>
  );
}

/**
 * «Añadir cuentas» en línea: cuántas (1–10, por omisión 1) y una sola confirmación. Después, cada tarjeta
 * nueva ofrece «Iniciar sesión». Con una sola cuenta se le puede dar un nombre propio (plegado).
 */
export function AddAccountsPanel({ tool, toolName, accounts, onClose }: Props) {
  const [count, setCount] = useState(1);
  const [name, setName] = useState("");
  const items = useProvisionItems(tool);
  const op = useOperation();
  const custom = count === 1 && name.trim() !== "";
  const preview = custom ? [{ name: name.trim(), command: defaultCommand(tool, name.trim()) }] : previewAccounts(tool, accounts, count);
  const create = () => op.run((b) => custom
    ? b.StartAddAccount({ tool, name: name.trim(), command: "", copy: items.data?.defaults ?? [] })
    : b.StartAddAccounts(tool, count));
  if (op.state.phase === "done") {
    return (
      <Callout tone="ok" role="status" title={count === 1 ? "Cuenta creada" : `${count} cuentas creadas`} aria-label="Cuentas creadas">
        <LineList lines={op.state.result} />
        <p className="text-muted-foreground">Inicia sesión en cada una desde su tarjeta.</p>
        <Button size="sm" className="w-fit" onClick={onClose}>Listo</Button>
      </Callout>
    );
  }
  return (
    <Card aria-label="Añadir cuentas" role="region">
      <CardContent>
        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="flex flex-col">
            <p className="text-sm font-semibold">¿Cuántas cuentas nuevas de {toolName}?</p>
            <p className="text-[13px] text-muted-foreground">Cada una con su comando y la configuración de la principal.</p>
          </div>
          <Stepper value={count} onChange={setCount} />
        </div>
        <ul className="flex flex-wrap gap-1.5" aria-label="Nombres de las cuentas nuevas">
          {preview.map((p) => <li key={p.name}><Badge tone="accent" className="font-mono">{p.command}</Badge></li>)}
        </ul>
        {count === 1 && (
          <Disclosure label="Ponerle un nombre propio">
            <TextField label="Nombre de la cuenta (opcional)" value={name} onChange={setName} placeholder="p. ej., trabajo"
              hint="Minúsculas, números y guiones. Vacío: el siguiente número libre." />
          </Disclosure>
        )}
        <SetupNotice />
      </CardContent>
      <CardFooter>
        <Button onClick={onClose}>Cancelar</Button>
        <Button variant="primary" onClick={() => void create()} disabled={op.state.phase !== "idle"}>
          <UserPlus aria-hidden="true" /> {count === 1 ? "Crear la cuenta" : `Crear ${count} cuentas`}
        </Button>
      </CardFooter>
      <OpDialog title="Añadir cuentas" op={op} inlineDone />
    </Card>
  );
}
