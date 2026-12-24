import { useRef, useState } from "react";
import { Callout } from "../../../components/Callout";
import { ErrorNote } from "../../../components/ErrorNote";
import { PasswordField } from "../../../components/form/PasswordField";
import { Button } from "../../../components/ui/button";
import type { Operation } from "../../../hooks/useOperation";
import { takeSecret } from "../../../lib/secret";

/** El servidor pide la contraseña: se escribe aquí y se vuelve a entrar. La operación es de la pantalla: al entrar, este aviso se va. */
export function PasswordNotice({ server, op }: { server: string; op: Operation }) {
  const pass = useRef<HTMLInputElement>(null);
  const [missing, setMissing] = useState(false);
  const enter = () => {
    const secret = takeSecret(pass);
    setMissing(!secret);
    if (!secret) return void pass.current?.focus();
    void op.run((b) => b.StartServerConnect({ name: server, target: "", port: 0, identity: "" }, secret));
  };
  return (
    <Callout tone="warn" title={`${server} pide la contraseña`} className="mb-5">
      <p className="text-[0.8125rem]">La conexión se cerró y copysse no guarda contraseñas: escríbela para volver a entrar.</p>
      <form aria-label={`Entrar en ${server}`} className="flex max-w-md flex-col gap-3" onSubmit={(e) => { e.preventDefault(); enter(); }}>
        <PasswordField label="Contraseña del servidor" inputRef={pass} />
        <ErrorNote message={missing ? "Falta la contraseña." : undefined} />
        <div><Button type="submit" size="sm" variant="primary">Entrar</Button></div>
      </form>
    </Callout>
  );
}
