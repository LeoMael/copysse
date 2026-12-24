import { useState } from "react";
import type { LoosePushReq } from "../../bridge/workspaceTypes";
import { passphraseProblem } from "../../components/flow/passphrase";
import { usePassphrasePair, type PassphraseInput } from "../../components/flow/usePassphrasePair";

const PHRASE = "frase de lo suelto";

export interface LooseState {
  /** Libre: sin cifrar y sin frase. */
  plain: boolean;
  setPlain: (plain: boolean) => void;
  label: string;
  setLabel: (label: string) => void;
  phrase: Omit<PassphraseInput, "take">;
  /** Qué falta ("" = nada). */
  missing: string;
  /** Cómo va y su frase, sacada de los campos una sola vez; null si no vale (se dice junto a ellos). `count`: con varias, sin nombre. */
  take: (count: number) => { how: Pick<LoosePushReq, "plain" | "label">; secret: string } | null;
}

/** Subir algo suelto: con una frase suya (por defecto) o libre, y un nombre opcional. */
export function useLoose(): LooseState {
  const [plain, setPlain] = useState(false);
  const [label, setLabel] = useState("");
  const { take: takePhrase, ...phrase } = usePassphrasePair();
  const take = (count: number) => {
    const secret = plain ? "" : takePhrase(PHRASE);
    return secret === null ? null : { how: { plain, label: count === 1 ? label.trim() : "" }, secret };
  };
  return { plain, setPlain, label, setLabel, phrase, missing: plain ? "" : passphraseProblem(phrase.pass, PHRASE), take };
}

/** Lo que no toca en cada tipo va vacío. */
export const LOOSE_REQ: Omit<LoosePushReq, "server" | "kind" | "tool" | "account"> = { plain: false, label: "", ids: [], withMemory: false, refs: [], withSecrets: false,
  mode: "token", ttlHours: 0, keep: false };
