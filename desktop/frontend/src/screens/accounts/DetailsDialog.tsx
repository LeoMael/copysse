import type { Account } from "../../bridge/types";
import { Button } from "../../components/ui/button";
import { Dialog, DialogContent, DialogFooter } from "../../components/ui/dialog";
import { accountLabel } from "../../lib/accounts";

/** Detalles técnicos de una cuenta (carpeta, nombre interno…): fuera de la vista principal. */
export function DetailsDialog({ account: a, onClose }: { account: Account; onClose: () => void }) {
  const rows: [string, string][] = [["Carpeta", a.home], ["Nombre de la cuenta", a.name], ["Comando", a.command], ["Inicio de sesión", a.auth]];
  return (
    <Dialog open>
      <DialogContent title={accountLabel(a)} description="Detalles" onEscape={onClose} closable>
        <dl className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-[0.8125rem]">
          {rows.map(([k, v]) => (
            <div key={k} className="contents">
              <dt className="text-muted-foreground">{k}</dt>
              <dd className="break-all font-mono">{v || "—"}</dd>
            </div>
          ))}
        </dl>
        <DialogFooter><Button variant="primary" onClick={onClose}>Cerrar</Button></DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
