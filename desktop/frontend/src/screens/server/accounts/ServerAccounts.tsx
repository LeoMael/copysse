import { InSpace } from "../../../components/workspace/InSpace";
import { NoOwnServer } from "../NoOwnServer";
import type { ServerTabProps } from "../types";
import { DeliveryList } from "./DeliveryList";

/** Servidor → Cuentas: las que dejaste en tu servidor. Nunca pasan por un grupo. */
export function ServerAccounts({ server, space, onNavigate }: ServerTabProps) {
  if (!server) return <NoOwnServer onNavigate={onNavigate}>Las cuentas van a un workspace tuyo, no a los grupos.</NoOwnServer>;
  return (
    <InSpace key={server.name} server={server} space={space}>
      {(d) => <DeliveryList server={server.name} space={d.space} onNavigate={onNavigate} />}
    </InSpace>
  );
}
