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
  /** La elegida (por omisión, la más reciente). */
  delivery: Delivery | undefined;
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
}

const newestFirst = (a: Delivery, b: Delivery) => b.createdAt.localeCompare(a.createdAt);

/** Traer mi cuenta desde el servidor: qué entrega, en qué cuenta y la frase de entrega (leída al enviar y borrada). */
export function useServerReceive(server: Server, initial: { tool?: string; account?: string }): ServerReceiveState {
  const deliveries = useDeliveries(server.name);
  const pendingList = (deliveries.data ?? []).filter((d) => d.state === "pending").sort(newestFirst);
  const [pickedId, pick] = useState<string | null>(null);
  const delivery = pendingList.find((d) => d.id === pickedId) ?? pendingList[0];
  const all = useAccountChoice("auth", { tool: delivery?.tool ?? initial.tool, account: initial.account });
  const choice = { ...all, groups: all.groups.filter((g) => !delivery || g.tool.id === delivery.tool) };
  const [target, setTarget] = useState<Target>(initial.account ? "pick" : "file");
  const [missing, setMissing] = useState(false);
  const pass = useRef<HTMLInputElement>(null);
  const op = useOperation();
  const install = () => {
    if (!delivery) return;
    const secret = takeSecret(pass);
    setMissing(!secret);
    if (!secret) return void pass.current?.focus();
    const own = target === "pick" && choice.tool?.id === delivery.tool;
    void op.run((b) => b.StartAccountPull({ server: server.name, delivery: delivery.id, tool: own ? delivery.tool : "",
      account: own ? choice.account : "" }, secret));
  };
  return { deliveries, pendingList, delivery, pick, choice, target, setTarget, pass, missing, op, install };
}
