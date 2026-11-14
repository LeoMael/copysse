import { useRef, useState } from "react";
import { useBridge } from "../../bridge/context";
import { errorMessage } from "../../bridge/errors";
import type { Line } from "../../bridge/types";
import { FileDrop } from "../../components/FileDrop";
import type { Navigate } from "../types";
import { CheckingFile, isKnownKind, KIND_INFO, UnknownFileNote } from "./fileKind";

interface Props {
  tool?: string;
  onNavigate: Navigate;
  big?: boolean;
}

type Status =
  | { kind: "idle" | "checking"; path: string }
  | { kind: "unknown"; path: string; detail: Line[] }
  | { kind: "error"; path: string; message: string };

/**
 * "Importar archivo": suelta cualquier archivo de copysse; DetectFile dice qué contiene y se abre el
 * asistente adecuado (D para conversaciones, B para una cuenta) con el archivo ya elegido.
 */
export function ImportAnyFile({ tool, onNavigate, big }: Props) {
  const bridge = useBridge();
  const [status, setStatus] = useState<Status>({ kind: "idle", path: "" });
  const seq = useRef(0);

  const onPath = (path: string) => {
    const n = ++seq.current;
    setStatus({ kind: "checking", path });
    bridge.DetectFile(path).then(
      (fk) => {
        if (n !== seq.current) return;
        if (isKnownKind(fk.kind)) onNavigate({ screen: KIND_INFO[fk.kind].screen, tool, path });
        else setStatus({ kind: "unknown", path, detail: fk.detail ?? [] });
      },
      (e: unknown) => n === seq.current && setStatus({ kind: "error", path, message: errorMessage(e) }),
    );
  };

  return (
    <div className="stack">
      <FileDrop path={status.path} onPath={onPath} pickTitle="Importar archivo de copysse" big={big}
        prompt={<>Suelta aquí cualquier archivo de copysse</>} />
      <p className="hint">Conversaciones o una cuenta: copysse mira qué contiene y te lleva al asistente adecuado.</p>
      {status.kind === "checking" && <CheckingFile />}
      {status.kind === "unknown" && <UnknownFileNote detail={status.detail} />}
      {status.kind === "error" && <UnknownFileNote detail={[]} error={status.message} />}
    </div>
  );
}
