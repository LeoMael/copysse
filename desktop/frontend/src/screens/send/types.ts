import type { Server } from "../../bridge/serverTypes";
import type { Destinations } from "../../hooks/useDestinations";
import type { Navigate, Via } from "../types";

/** Lo que recibe cada flujo de Llevar (conversaciones, skills o la cuenta). */
export interface SendFlowProps {
  /** Terminado (useDone): «Qué» y «A dónde» se quitan mientras se ve el éxito. Estable entre pintados. */
  onDone: (done: boolean) => void;
  via: Via;
  /** Cambiar de destino desde dentro del flujo. */
  onVia: (via: Via) => void;
  /** Tu servidor (el último usado), si hay uno. */
  server: Server | undefined;
  /** Dónde dentro del servidor (con `via: "server"`): un workspace, un grupo o suelto. Lo elige «A dónde». */
  dest: Destinations;
  /** Lo preelegido al llegar. */
  tool?: string;
  account?: string;
  chats?: string[];
  exts?: string[];
  onNavigate: Navigate;
}

/** El número del primer apartado de cada flujo (tras «Qué» y «A dónde»). */
export const FIRST_STEP = 3;
