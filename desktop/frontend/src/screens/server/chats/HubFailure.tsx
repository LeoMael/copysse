import { ErrorNote } from "../../../components/ErrorNote";
import { LineList } from "../../../components/LineList";
import type { HubFailed } from "./useServerChatsOps";

/** La última subida (o bajada) que falló: se queda a la vista hasta que se vuelve a intentar. */
export function HubFailure({ failed }: { failed: HubFailed | null }) {
  if (!failed) return null;
  return (
    <ErrorNote message={failed.kind === "push" ? "La última subida falló" : "La última vez que intentaste traer falló"}
      todo={failed.kind === "push" ? "vuelve a intentarlo; lo que no se subió sigue en este equipo." : "vuelve a intentarlo; lo del servidor sigue allí."}>
      <LineList lines={failed.lines} label="Qué falló" />
    </ErrorNote>
  );
}
