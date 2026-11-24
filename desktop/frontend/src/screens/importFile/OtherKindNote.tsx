import { Callout } from "../../components/Callout";
import { KIND_INFO, type KnownKind } from "./fileKind";

/** El archivo es del otro tipo: se trae igual, aquí mismo, y se dice. */
export function OtherKindNote({ expected, got }: { expected: KnownKind; got: KnownKind }) {
  return (
    <Callout tone="info" role="status" aria-label="Otro tipo de archivo"
      title={`Este archivo contiene ${KIND_INFO[got].contains}, no ${KIND_INFO[expected].contains}.`}>
      <p className="text-muted-foreground">No pasa nada: te lo traemos igual desde aquí.</p>
    </Callout>
  );
}
