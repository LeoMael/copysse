import { NoOwnServer } from "../NoOwnServer";
import type { ServerTabProps } from "../types";
import { DeliveryList } from "./DeliveryList";

/** Servidor → Cuentas: las que dejaste en tu servidor. Nunca pasan por un grupo. */
export function ServerAccounts({ server, onNavigate }: ServerTabProps) {
  if (!server) return <NoOwnServer onNavigate={onNavigate}>Las cuentas van a tu espacio personal, no a los grupos.</NoOwnServer>;
  return <DeliveryList key={server.name} server={server} onNavigate={onNavigate} />;
}
