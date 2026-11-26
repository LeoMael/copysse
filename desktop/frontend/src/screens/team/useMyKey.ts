import { useState } from "react";
import { useOperation, type Operation } from "../../hooks/useOperation";
import type { Query } from "../../hooks/useQuery";
import { useSSHKey } from "../../hooks/serverQueries";
import type { SSHKeyInfo } from "../../bridge/teamTypes";

export interface MyKey {
  /** Se pidió verla (hasta entonces no se busca). */
  shown: boolean;
  show: () => void;
  key: Query<SSHKeyInfo>;
  /** Crear la llave dedicada (la confirmación la pide el backend); al terminar, la lectura se repite sola. */
  op: Operation;
  create: () => void;
}

/** «Mostrar mi llave pública»: la que usaría copysse en este equipo, para pasársela a quien administra el servidor. */
export function useMyKey(): MyKey {
  const [shown, setShown] = useState(false);
  const key = useSSHKey(shown);
  const op = useOperation();
  return { shown, show: () => setShown(true), key, op, create: () => void op.run((b) => b.StartSSHKeyCreate()) };
}
