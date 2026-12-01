import { useCallback, useRef, useState } from "react";
import type { What } from "../types";
import type { PartInfo, SendGroup, StartOp } from "./sendPart";
import { FIRST_STEP } from "./types";

export interface GroupState {
  group: SendGroup;
  infos: Partial<Record<What, PartInfo>>;
  startOf: (what: What) => StartOp | null;
}

/** Lo que dice cada cosa marcada (useSendPart) y en qué número empieza. */
export function useSendGroup(whats: What[]): GroupState {
  const [infos, setInfos] = useState<Partial<Record<What, PartInfo>>>({});
  const starts = useRef<Partial<Record<What, () => StartOp | null>>>({});
  const report = useCallback((what: What, info: PartInfo | null) => setInfos((cur) => ({ ...cur, [what]: info ?? undefined })), []);
  const setStart = useCallback((what: What, start: () => StartOp | null) => { starts.current[what] = start; }, []);
  const startOf = useCallback((what: What) => starts.current[what]?.() ?? null, []);
  const from: Partial<Record<What, number>> = {};
  let n = FIRST_STEP;
  for (const w of whats) {
    from[w] = n;
    n += infos[w]?.steps ?? 1;
  }
  return { group: { from, report, setStart }, infos, startOf };
}
