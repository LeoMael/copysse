import { useLayoutEffect } from "react";

/** Avisa a la pantalla de que el flujo terminó (o volvió a empezar): mientras dura el éxito, solo se ve el éxito. */
export function useDone(done: boolean, onDone: (done: boolean) => void) {
  useLayoutEffect(() => {
    onDone(done);
    return () => onDone(false);
  }, [done, onDone]);
}
