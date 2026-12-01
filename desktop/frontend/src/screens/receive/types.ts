import type { Server } from "../../bridge/serverTypes";
import type { ScreenProps } from "../types";

/** Lo que recibe cada cosa que se trae del servidor. */
export interface ReceiveFlowProps extends ScreenProps {
  /** Terminado (useDone): «Qué» se quita mientras se ve el éxito. Estable entre pintados. */
  onDone: (done: boolean) => void;
  /** El servidor personal; undefined si solo hay grupos. */
  server: Server | undefined;
}
