import { KeyRound } from "lucide-react";
import { useRef, useState } from "react";
import { Callout } from "../../../components/Callout";
import { ErrorNote } from "../../../components/ErrorNote";
import { PasswordField } from "../../../components/form/PasswordField";
import { OpDialog } from "../../../components/op/OpDialog";
import { Button } from "../../../components/ui/button";
import { useServers } from "../../../hooks/serverQueries";
import { useOperation } from "../../../hooks/useOperation";
import { takeSecret } from "../../../lib/secret";

/**
 * «No volver a pedir la contraseña»: pone una llave de este equipo en el servidor. Con la conexión aún abierta no hace falta
 * nada; sin ella (en Windows ssh no la mantiene), hay que escribir la contraseña una vez más.
 */
export function InstallKeyOffer({ server, onLater }: { server: string; onLater?: () => void }) {
  const op = useOperation();
  const pass = useRef<HTMLInputElement>(null);
  const [missing, setMissing] = useState(false);
  const srv = useServers().data?.find((s) => s.name === server);
  const again = srv !== undefined && srv.connection !== "connected";
  const install = () => {
    const secret = again ? takeSecret(pass) : "";
    setMissing(again && !secret);
    if (again && !secret) return void pass.current?.focus();
    void op.run((b) => b.StartServerInstallKey(server, secret));
  };
  if (op.state.phase === "done") return <Callout tone="ok" title="Este equipo ya no pide la contraseña">Entra en {server} con su propia llave.</Callout>;
  return (
    <Callout title="No volver a pedir la contraseña">
      <p className="text-[0.8125rem]">copysse no guarda la contraseña: sin una llave, la pedirá cada vez que se corte la conexión. Puede añadir la de este equipo al servidor; las que ya haya no cambian.</p>
      <form aria-label="No volver a pedir la contraseña" className="flex flex-col gap-3" onSubmit={(e) => { e.preventDefault(); install(); }}>
        {again && <PasswordField label="Contraseña del servidor" inputRef={pass} hint="Una vez más: la conexión anterior ya se cerró." />}
        <ErrorNote message={missing ? "Falta la contraseña." : undefined} />
        <div className="flex flex-wrap gap-2">
          <Button type="submit" size="sm" variant="primary"><KeyRound aria-hidden="true" /> Usar una llave…</Button>
          {onLater && <Button size="sm" onClick={onLater}>Ahora no</Button>}
        </div>
      </form>
      <OpDialog title="No volver a pedir la contraseña" op={op} inlineDone />
    </Callout>
  );
}
