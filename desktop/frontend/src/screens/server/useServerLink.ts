import { useState } from "react";
import { errorMessage } from "../../bridge/errors";
import { linkState, type LinkState } from "../../components/server/linkState";
import { useToasts } from "../../components/toasts/ToastProvider";
import { useServerSummary, useServerSwitch } from "../../hooks/spaceQueries";
import { useOperation, type Operation } from "../../hooks/useOperation";

export interface ServerLink {
  state: LinkState;
  /** Se desconectó a propósito: no se vuelve a entrar hasta pedirlo. */
  away: boolean;
  back: () => void;
  select: (name: string) => void;
  disconnect: () => void;
  /** Entrar con la contraseña, cuando la pide. */
  enter: Operation;
  askForget: () => void;
  forget: Operation;
}

/** La conexión con el servidor que se mira: cómo está, cambiar a otro, desconectar, volver a entrar y olvidarlo. */
export function useServerLink(server: string | undefined): ServerLink {
  const toast = useToasts();
  const { select, disconnect } = useServerSwitch();
  const [closed, setClosed] = useState("");
  const enter = useOperation();
  const forget = useOperation();
  const away = server !== undefined && closed === server;
  const summary = useServerSummary(away ? null : server);
  const fail = (e: unknown) => toast("error", errorMessage(e));
  return {
    state: linkState(summary, away), away, back: () => setClosed(""), enter, forget,
    select: (name) => { enter.reset(); select(name).catch(fail); },
    disconnect: () => {
      if (!server) return;
      setClosed(server); // antes de cerrarla: ninguna pestaña debe volver a abrirla
      disconnect(server).catch((e: unknown) => { setClosed(""); fail(e); });
    },
    askForget: () => { if (server) void forget.run((b) => b.StartServerForget(server)); },
  };
}
