import { useState } from "react";
import { ServerScreen } from "../screens/server/ServerScreen";
import type { Navigate, NavTarget } from "../screens/types";

interface Props {
  start?: Omit<NavTarget, "screen">;
  /** Recibe cada navegación (también las que se quedan en Servidor). */
  onNavigate?: Navigate;
}

/** La pantalla Servidor navegando entre sus pestañas y sus asistentes, como en la app. */
export function ServerNav({ start = {}, onNavigate }: Props) {
  const [at, setAt] = useState({ to: start, n: 0 });
  const go: Navigate = ({ screen, ...to }) => {
    onNavigate?.({ screen, ...to });
    if (screen === "server") setAt((cur) => ({ to, n: cur.n + 1 }));
  };
  return <ServerScreen key={at.n} {...at.to} onNavigate={go} />;
}
