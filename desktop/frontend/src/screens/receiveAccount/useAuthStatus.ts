import { useState } from "react";
import { useBridge } from "../../bridge/context";
import { errorMessage } from "../../bridge/errors";
import type { Line } from "../../bridge/types";

/** «Ver estado»: lo que dice la herramienta en este equipo (AuthStatus), a petición. */
export function useAuthStatus(tool: string, account: string) {
  const bridge = useBridge();
  const [status, setStatus] = useState<Line[] | null>(null);
  const check = () => {
    bridge.AuthStatus(tool, account).then(setStatus, (e: unknown) => setStatus([{ kind: "error", text: errorMessage(e) }]));
  };
  return { status, check };
}
