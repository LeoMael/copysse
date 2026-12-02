import { accountLabel, accountParts, type AccountNamed } from "../../lib/accounts";
import { cn } from "../../lib/cn";

interface Props {
  account: AccountNamed;
  /** La cuenta es de otro equipo (el servidor) y aquí no tiene comando: se nombra con el equipo. */
  device?: string;
  className?: string;
}

/**
 * Una cuenta, en todas las pantallas igual: su comando (`claude2`) en monoespaciada y bien visible, que es lo que la
 * distingue (varias cuentas pueden tener el mismo correo), y al lado, en secundario, el correo o su nombre. Es texto en
 * línea: dentro de una línea de datos se corta con ella y, sola en una caja, se corta con «…». Lo que se lee (también un
 * lector de pantalla) es lo mismo que accountLabel.
 */
export function AccountName({ account, device, className }: Props) {
  const { command, detail } = accountParts(account, device);
  return (
    <span className={cn("min-w-0 truncate", className)} title={accountLabel(account, device)}>
      {command && <><code className="font-semibold text-foreground">{command}</code>{" · "}</>}
      <span className={cn(command && "text-muted-foreground")}>{detail}</span>
    </span>
  );
}
