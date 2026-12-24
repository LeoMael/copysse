import { useState } from "react";
import { useOperation, type Operation } from "../../../hooks/useOperation";
import { hostOf, PERSONAL_SETUP, SERVER_USER, suggestedName, validTarget } from "../../../lib/server";

/** Lo elegido en «Preparar un usuario dedicado». */
export interface SetupForm {
  /** administrador@equipo. */
  target: string;
  /** "" = el que propone copysse (del nombre del equipo). */
  name: string;
}

export interface ServerSetupState {
  form: SetupForm;
  patch: (p: Partial<SetupForm>) => void;
  /** Con qué usuario@equipo entrará copysse y cómo se llamará aquí. */
  login: string;
  name: string;
  /** El destino tiene forma de usuario@equipo. */
  targetOk: boolean;
  /** Se intentó enviar sin destino válido: se dice junto al campo. */
  showTargetError: boolean;
  op: Operation;
  submit: () => void;
}

/** Todo el estado de «Preparar un usuario dedicado». */
export function useServerSetup(): ServerSetupState {
  const [form, setForm] = useState<SetupForm>({ target: "", name: "" });
  const [tried, setTried] = useState(false);
  const op = useOperation();
  const host = hostOf(form.target);
  const targetOk = validTarget(form.target);
  const submit = () => {
    setTried(true);
    if (targetOk) void op.run((b) => b.StartServerSetup({ ...PERSONAL_SETUP, admin: form.target.trim(), name: form.name.trim() }));
  };
  return { form, patch: (p) => setForm((f) => ({ ...f, ...p })), login: host ? `${SERVER_USER}@${host}` : "",
    name: host ? form.name.trim() || suggestedName(host) : "", targetOk, showTargetError: tried && !targetOk, op, submit };
}
