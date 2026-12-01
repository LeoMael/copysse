import type { FileKind } from "../../bridge/types";
import { ErrorNote } from "../../components/ErrorNote";
import { LineList } from "../../components/LineList";
import type { Query } from "../../hooks/useQuery";
import { UNKNOWN_TODO } from "./fileKind";

const NOT_COPYSSE = "Este archivo no es de copysse: no contiene conversaciones, skills ni una cuenta.";

/**
 * El archivo elegido no es de copysse (o no se pudo leer): se dice en lenguaje llano, con el detalle del
 * backend y qué hacer. Si es de copysse (o aún no se sabe), nada.
 */
export function UnknownFileNote({ path, kind }: { path: string; kind: Query<FileKind> }) {
  if (!path) return null;
  if (kind.error) return <ErrorNote message={kind.error} todo={UNKNOWN_TODO} />;
  if (kind.data?.kind !== "unknown") return null;
  return <ErrorNote message={NOT_COPYSSE} todo={UNKNOWN_TODO}><LineList lines={kind.data.detail ?? []} /></ErrorNote>;
}
