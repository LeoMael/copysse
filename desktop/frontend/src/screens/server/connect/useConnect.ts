import { useRef, useState, type RefObject } from "react";
import type { SSHHost } from "../../../bridge/connectTypes";
import { useOperation, type Operation } from "../../../hooks/useOperation";
import { takeSecret } from "../../../lib/secret";
import { suggestedName, validName, validTarget } from "../../../lib/server";

/** Lo elegido en «Conectar un servidor». Sin secretos: la contraseña vive solo en su campo. */
export interface ConnectForm {
  /** El alias de ~/.ssh/config elegido ("" = escrito a mano). */
  alias: string;
  host: string;
  port: string;
  user: string;
  how: "key" | "password";
  /** La llave privada ("" = la del alias o la que elija ssh). */
  identity: string;
  /** "" = el que se propone. */
  name: string;
}

const EMPTY: ConnectForm = { alias: "", host: "", port: "", user: "", how: "key", identity: "", name: "" };

export interface ConnectState {
  form: ConnectForm;
  patch: (p: Partial<ConnectForm>) => void;
  /** Rellena todo con un alias. */
  pickHost: (h: SSHHost) => void;
  /** Cómo se llamará en copysse. */
  name: string;
  /** A dónde: el alias o usuario@equipo ("" si aún falta). */
  target: string;
  /** Qué falta ("" = nada). */
  missing: string;
  pass: RefObject<HTMLInputElement | null>;
  /** Se intentó conectar con contraseña sin escribirla. */
  noPassword: boolean;
  op: Operation;
  submit: () => void;
}

/** El puerto como lo quiere el backend: 0 = el de ssh; null si no es un puerto. */
function portOf(text: string): number | null {
  const t = text.trim();
  if (t === "") return 0;
  const n = Number(t);
  return /^\d+$/.test(t) && n >= 1 && n <= 65535 ? n : null;
}

function targetOf({ alias, user, host }: ConnectForm): string {
  if (alias) return alias;
  const h = host.trim();
  const target = `${user.trim()}@${h.includes(":") && !h.startsWith("[") ? `[${h}]` : h}`;
  return validTarget(target) ? target : "";
}

function missingOf(f: ConnectForm, name: string): string {
  if (!f.host.trim()) return "Escribe dónde está tu servidor.";
  if (!f.alias && !f.user.trim()) return "Falta el usuario.";
  if (!targetOf(f)) return "Revisa el equipo y el usuario.";
  if (portOf(f.port) === null) return "El puerto es un número del 1 al 65535.";
  return validName(name) ? "" : "El nombre solo puede llevar minúsculas, números y guiones.";
}

/** Todo el estado de «Conectar un servidor». Al enviar, la contraseña sale de su campo una sola vez. */
export function useConnect(): ConnectState {
  const [form, setForm] = useState<ConnectForm>(EMPTY);
  const [noPassword, setNoPassword] = useState(false);
  const pass = useRef<HTMLInputElement>(null);
  const op = useOperation();
  // Cambiar el equipo, el usuario o el puerto deja de ser el alias: manda lo escrito.
  const patch = (p: Partial<ConnectForm>) => setForm((f) => ({ ...f, ...("host" in p || "user" in p || "port" in p ? { alias: "" } : {}), ...p }));
  const pickHost = (h: SSHHost) => setForm((f) => ({ ...f, alias: h.alias, host: h.host || h.alias, user: h.user, port: h.port && h.port !== 22 ? String(h.port) : "", identity: "" }));
  const name = form.name.trim() || (form.host.trim() ? suggestedName(form.alias || form.host.trim()) : "");
  const missing = missingOf(form, name);
  const target = targetOf(form);
  const submit = () => {
    if (missing) return;
    const byPassword = form.how === "password";
    const secret = byPassword ? takeSecret(pass) : "";
    setNoPassword(byPassword && !secret);
    if (byPassword && !secret) return void pass.current?.focus();
    const port = form.alias ? 0 : portOf(form.port) ?? 0;
    void op.run((b) => b.StartServerConnect({ name, target, port, identity: byPassword ? "" : form.identity }, secret));
  };
  return { form, patch, pickHost, name, target, missing, pass, noPassword, op, submit };
}
