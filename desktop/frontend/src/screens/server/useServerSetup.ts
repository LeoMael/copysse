import { useState } from "react";
import { usePassphrasePair, type PassphraseInput } from "../../components/flow/usePassphrasePair";
import { useOperation, type Operation } from "../../hooks/useOperation";
import { hostOf, PERSONAL_SETUP, SERVER_USER, suggestedName, validTarget } from "../../lib/server";

/** Lo elegido en «Preparar mi servidor». Sin secretos: la frase vive solo en los campos. */
export interface SetupForm {
  /** administrador@equipo o, con `existing`, tu usuario en el servidor. */
  target: string;
  /** "" = el que propone copysse (del nombre del equipo). */
  name: string;
  /** «Usar un usuario que ya tengo»: solo se registra (server add), sin administrador. */
  existing: boolean;
  /** Con `existing`, la llave privada de este equipo ("" = la que elija ssh). */
  identity: string;
}

export interface ServerSetupState {
  form: SetupForm;
  patch: (p: Partial<SetupForm>) => void;
  /** Cambia entre tu usuario y el de copysse: el destino se escribe de nuevo (uno es un administrador y el otro no). */
  setExisting: (existing: boolean) => void;
  /** Con qué usuario@equipo entrará copysse y cómo se llamará aquí. */
  login: string;
  name: string;
  /** El destino tiene forma de usuario@equipo. */
  targetOk: boolean;
  /** Se intentó enviar sin destino válido: se dice junto al campo. */
  showTargetError: boolean;
  phrase: Omit<PassphraseInput, "take">;
  op: Operation;
  submit: () => void;
}

/**
 * Todo el estado de «Preparar mi servidor». Al enviar, la frase del espacio sale de los campos una sola vez;
 * `onStart` avisa de que empieza (la pantalla deja de depender de si ya hay servidores).
 */
export function useServerSetup(onStart: () => void): ServerSetupState {
  const [form, setForm] = useState<SetupForm>({ target: "", name: "", existing: false, identity: "" });
  const [tried, setTried] = useState(false);
  const patch = (p: Partial<SetupForm>) => setForm((f) => ({ ...f, ...p }));
  const setExisting = (existing: boolean) => { patch({ existing, target: "" }); setTried(false); };
  const { take, ...phrase } = usePassphrasePair();
  const op = useOperation();
  const host = hostOf(form.target);
  const targetOk = validTarget(form.target);
  const user = form.existing ? form.target.trim().split("@")[0] : SERVER_USER;
  const name = form.name.trim() || suggestedName(host);
  const submit = () => {
    setTried(true);
    if (!targetOk) return;
    const secret = take("frase de tu espacio");
    if (secret === null) return;
    onStart();
    const target = form.target.trim();
    void op.run((b) => (form.existing
      ? b.StartServerUse({ name, target, identity: form.identity.trim() }, secret)
      : b.StartServerSetup({ ...PERSONAL_SETUP, admin: target, name: form.name.trim() }, secret)));
  };
  return { form, patch, setExisting, login: host ? `${user}@${host}` : "", name: host ? name : "", targetOk,
    showTargetError: tried && !targetOk, phrase, op, submit };
}
