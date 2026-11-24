import { useEffect, useRef } from "react";
import type { Operation } from "../../hooks/useOperation";

/** Si se deja la pantalla (o el apartado) con la operación en marcha, se cancela. */
export function useCancelOnLeave(op: Operation) {
  const { phase, opId } = op.state;
  const { cancel } = op;
  const running = phase === "running" && opId !== null;
  const cancelRef = useRef(cancel);
  useEffect(() => { cancelRef.current = running ? cancel : () => {}; }, [running, cancel]);
  useEffect(() => () => cancelRef.current(), []);
}
