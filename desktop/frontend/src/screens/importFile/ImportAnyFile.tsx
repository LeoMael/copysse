import { useEffect, useState } from "react";
import { FileDrop } from "../../components/FileDrop";
import { useFileKind } from "../../hooks/queries";
import type { Navigate } from "../types";
import { fileStatus, isKnownKind } from "./fileKind";
import { UnknownFileNote } from "./UnknownFileNote";

/**
 * Zona de Inicio: suelta cualquier archivo de copysse; DetectFile dice qué contiene y se abre Traer → De un
 * archivo con él ya elegido.
 */
export function ImportAnyFile({ onNavigate }: { onNavigate: Navigate }) {
  const [path, setPath] = useState("");
  const kind = useFileKind(path);
  const known = kind.data && isKnownKind(kind.data.kind) ? kind.data.kind : undefined;
  useEffect(() => {
    if (known) onNavigate({ screen: "receive", tab: "file", path });
  }, [known, path, onNavigate]);
  return (
    <div className="flex flex-col gap-3">
      <FileDrop path={path} onPath={setPath} pickTitle="Importar archivo de copysse" status={path ? fileStatus(kind) : undefined}
        prompt="Suelta aquí cualquier archivo de copysse"
        hint="Conversaciones, skills o una cuenta: copysse mira qué contiene y sigue desde ahí." />
      <UnknownFileNote path={path} kind={kind} />
    </div>
  );
}
