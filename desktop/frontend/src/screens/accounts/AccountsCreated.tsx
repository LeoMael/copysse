import type { Line } from "../../bridge/types";
import { Callout } from "../../components/Callout";
import { LineList } from "../../components/LineList";
import { Button } from "../../components/ui/button";

/** Resultado de «Añadir cuentas»: lo que dijo el backend y el paso siguiente (iniciar sesión en cada una). */
export function AccountsCreated({ count, lines, onClose }: { count: number; lines: Line[]; onClose: () => void }) {
  return (
    <Callout tone="ok" role="status" title={count === 1 ? "Cuenta creada" : `${count} cuentas creadas`} aria-label="Cuentas creadas">
      <LineList lines={lines} />
      <p className="text-muted-foreground">Ahora inicia sesión en cada una con el botón de su fila.</p>
      <Button size="sm" className="w-fit" onClick={onClose}>Listo</Button>
    </Callout>
  );
}
