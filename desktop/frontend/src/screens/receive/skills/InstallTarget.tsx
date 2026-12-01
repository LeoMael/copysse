import { useState } from "react";
import { AccountPicker } from "../../../components/account/AccountPicker";
import type { ExtDest } from "../../../components/ext/useExtDest";
import { useExtDest } from "../../../components/ext/useExtDest";
import { RadioCard, RadioGroup } from "../../../components/ui/radio-group";
import { findOption } from "../../../lib/accountChoice";
import { toolName } from "../../../lib/tools";

export interface InstallTargetState {
  dest: ExtDest;
  pick: boolean;
  setPick: (v: boolean) => void;
  /** Lo que va en la petición: "" = la herramienta de cada una y su cuenta principal. */
  to: { toTool: string; toAccount: string };
  /** A dónde, en pocas palabras. */
  label: string;
}

/** Dónde se instala: por omisión, en su misma herramienta (cuenta principal); o una cuenta elegida. */
export function useInstallTarget(tool?: string, account?: string): InstallTargetState {
  const dest = useExtDest();
  const [pick, setPick] = useState(Boolean(tool));
  const wanted = findOption(dest.groups, dest.value) && dest.value;
  const [touched, setTouched] = useState(false);
  const initial = tool && !touched ? findOption(dest.groups, { tool, account: account ?? "" })?.ref : undefined;
  const value = initial ?? wanted;
  const set: ExtDest["set"] = (r) => { setTouched(true); dest.set(r); };
  const option = findOption(dest.groups, value ?? null);
  const on = pick && Boolean(value);
  return {
    dest: { ...dest, value: value ?? null, set }, pick, setPick,
    to: on ? { toTool: value!.tool, toAccount: value!.account } : { toTool: "", toAccount: "" },
    label: on && option ? `${toolName(value!.tool)} · ${option.label}` : "Su herramienta (cuenta principal)",
  };
}

/** Elegir dónde se instala. */
export function InstallTarget({ t }: { t: InstallTargetState }) {
  return (
    <>
      <RadioGroup aria-label="Dónde se instala" value={t.pick ? "pick" : "own"} onValueChange={(v) => t.setPick(v === "pick")}>
        <RadioCard value="own" title="En su misma herramienta" recommended>En la cuenta principal de su herramienta.</RadioCard>
        <RadioCard value="pick" title="Elegir la cuenta" disabled={!t.dest.value}>De la misma herramienta o de otra: lo que la otra no entienda se avisa.</RadioCard>
      </RadioGroup>
      {t.pick && <AccountPicker groups={t.dest.groups} value={t.dest.value} onChange={t.dest.set} label="Cuenta de destino" />}
    </>
  );
}
