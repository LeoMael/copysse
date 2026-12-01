import type { OpConfirmDetails } from "../bridge/opTypes";

const DETAIL_KEYS = ["memory", "remove", "trash", "code", "secrets", "stop", "delivery"] as const satisfies readonly (keyof OpConfirmDetails)[];

/** Solo los detalles de una pregunta (op:confirm) que hayan llegado. */
export function confirmDetailsOf(d: OpConfirmDetails): OpConfirmDetails {
  return Object.fromEntries(DETAIL_KEYS.filter((k) => d[k] !== undefined && d[k] !== null).map((k) => [k, d[k]]));
}
