import { useRef, useState, type RefObject } from "react";
import type { Delivery, Server } from "../../bridge/serverTypes";
import { useDeliveries } from "../../hooks/serverQueries";
import { useAccountChoice, type AccountChoice } from "../../hooks/useAccountChoice";
import { useOperation, type Operation } from "../../hooks/useOperation";
import type { Query } from "../../hooks/useQuery";
import { takeSecret } from "../../lib/secret";
import type { Target } from "./TargetSection";

export interface ServerReceiveState {
  deliveries: Query<Delivery[]>;
  /** Las pendientes, la más reciente primero. */
  pendingList: Delivery[];
  /** La elegida (por omisión, la pedida al llegar o la más reciente, salvo que vaya sin frase: esa se elige a mano). */
  delivery: Delivery | undefined;
  /** La que se pidió o se eligió ya no está pendiente: no se pasa a otra sola. */
  gone: boolean;
  pick: (id: string) => void;
  /** Cuentas de la herramienta de la entrega (solo esas pueden recibirla). */
  choice: AccountChoice;
  target: Target;
  setTarget: (t: Target) => void;
  pass: RefObject<HTMLInputElement | null>;
  /** Se intentó instalar sin escribir la frase. */
  missing: boolean;
  op: Operation;
  install: () => void;
  /** La que se instaló iba con frase. */
  withPhrase: boolean;
}

const newestFirst = (a: Delivery, b: Delivery) => b.createdAt.localeCompare(a.createdAt);

/** Traer una cuenta desde el servidor: qué entrega, en qué cuenta y su frase de entrega (leída al enviar y borrada), si la lleva. */
export function useServerReceive(server: Server, space: string, initial: { tool?: string; account?: string; delivery?: string }): ServerReceiveState {
  const deliveries = useDeliveries(server.name, space);
  const pendingList = (deliveries.data ?? []).filter((d) => d.state === "pending").sort(newestFirst);
  const [pickedId, pick] = useState<string | null>(initial.delivery ?? null);
  const auto = pickedId === null && pendingList[0] && !pendingList[0].noPassphrase ? pendingList[0] : undefined;
  // La que se enseñó como elegida se queda elegida: si desaparece, no se cambia por otra.
  if (auto) pick(auto.id);
  const wantedId = pickedId ?? auto?.id;
  const delivery = pendingList.find((d) => d.id === wantedId);
  const all = useAccountChoice("auth", { tool: delivery?.tool ?? initial.tool, account: initial.account });
  const choice = { ...all, groups: all.groups.filter((g) => !delivery || g.tool.id === delivery.tool) };
  const [target, setTarget] = useState<Target>(initial.account ? "pick" : "file");
  const [missing, setMissing] = useState(false);
  const pass = useRef<HTMLInputElement>(null);
  const op = useOperation();
  const [withPhrase, setWithPhrase] = useState(true);
  const install = () => {
    if (!delivery) return;
    const noPassphrase = delivery.noPassphrase === true;
    const secret = noPassphrase ? "" : takeSecret(pass);
    setMissing(!secret && !noPassphrase);
    if (!secret && !noPassphrase) return void pass.current?.focus();
    setWithPhrase(!noPassphrase);
    const own = target === "pick" && choice.tool?.id === delivery.tool;
    void op.run((b) => b.StartAccountPull({ server: server.name, space, delivery: delivery.id, tool: own ? delivery.tool : "",
      account: own ? choice.account : "", noPassphrase }, secret));
  };
  const gone = Boolean(wantedId && deliveries.data && !delivery);
  return { deliveries, pendingList, delivery, gone, pick, choice, target, setTarget, pass, missing, op, install, withPhrase };
}
