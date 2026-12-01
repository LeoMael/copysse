import type { Account } from "../../bridge/types";
import { OpDialog } from "../../components/op/OpDialog";
import { DetailsDialog } from "./DetailsDialog";
import { LIVE_CHECK_RESULT, LiveCheckDialog } from "./LiveCheckDialog";
import { LoginDialog } from "./LoginDialog";
import { RemoveAccountDialog } from "./RemoveAccountDialog";
import type { AccountOps } from "./useAccountOps";

export type Pending = { kind: "remove" | "details" | "live"; account: Account } | null;

/** Los diálogos de Gestión → Cuentas: los que piden algo antes (quitar, comprobar, detalles) y los de cada operación. */
export function AccountDialogs({ pending, close, ops }: { pending: Pending; close: () => void; ops: AccountOps }) {
  return (
    <>
      {pending?.kind === "remove" && <RemoveAccountDialog account={pending.account} onClose={close} onSubmit={(logout) => { close(); ops.remove(pending.account, logout); }} />}
      {pending?.kind === "live" && <LiveCheckDialog account={pending.account} onClose={close} onConfirm={() => { close(); ops.live(pending.account); }} />}
      {pending?.kind === "details" && <DetailsDialog account={pending.account} onClose={close} />}
      <OpDialog title={ops.title} op={ops.op} />
      <LoginDialog op={ops.loginOp} account={ops.loggingIn} />
      <OpDialog title={LIVE_CHECK_RESULT} op={ops.liveOp} />
    </>
  );
}
