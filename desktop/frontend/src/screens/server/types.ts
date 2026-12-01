import type { Server } from "../../bridge/serverTypes";
import type { ScreenProps } from "../types";

/** Lo que recibe cada pestaña de Servidor. */
export interface ServerTabProps extends ScreenProps {
  /** El servidor personal elegido; undefined si solo hay grupos. */
  server: Server | undefined;
}
