// Métodos simulados de «Pasar el trabajo al servidor» (el asistente, la tarjeta de Inicio y Traer de vuelta).
import type { BridgeMethods } from "../api";
import { handoffBackSteps } from "./handoffBackOps";
import { handoffPlan, handoffSteps, installCopysseSteps } from "./handoffOps";
import type { Step } from "./runner";
import type { MockState } from "./state";

type StartOp = (steps: () => Step[]) => Promise<string>;
type Later = <T>(fn: () => T) => Promise<T>;
type HandoffMethods = Pick<BridgeMethods, "HandoffPreview" | "StartHandoff" | "HandoffStatus" | "StartHandoffBack" | "StartInstallCopysse">;

export function handoffOpsFor(st: MockState, op: StartOp, later: Later): HandoffMethods {
  return {
    HandoffPreview: (req) => later(() => handoffPlan(st, req)),
    StartHandoff: (req) => op(() => handoffSteps(st, req)),
    HandoffStatus: () => later(() => st.handoffs),
    StartHandoffBack: (req) => op(() => handoffBackSteps(st, req)),
    StartInstallCopysse: (server) => op(() => installCopysseSteps(st, server)),
  };
}
