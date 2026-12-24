// Guiones simulados de conectar, olvidar y no volver a pedir la contraseña. Pistas: la contraseña «incorrecta» falla; una llave con
// «frase» en su ruta pide su frase (op:input secreto); un servidor que no es un alias enseña antes su huella.
import type { ServerConnectReq } from "../connectTypes";
import type { Line } from "../types";
import type { Step } from "./runner";
import { register } from "./serverOps";
import type { MockState } from "./state";

const info = (text: string): Line => ({ kind: "info", text });
const ok = (text: string): Line => ({ kind: "ok", text });
const TARGET_RE = /^([\w.-]+@)?[\w.:[\]-]+$/;

const askPassword = (target: string): Step => ({ kind: "error", needsPassword: true,
  lines: [{ kind: "error", text: `el servidor pide la contraseña de ${target}: la que escribiste no vale` }] });

function hostKeyAsk(host: string): Step[] {
  return [
    { kind: "review", lines: [{ kind: "danger", text: `Servidor nuevo: ${host}` }, info("  Huella ED25519: SHA256:Zk1c5yVt7pLr2aHs9eBw4fGj6iKoTqXvYzuN3x8Qm0d")] },
    { kind: "confirm", id: "host_key", danger: true, question: { kind: "danger", text: `Es la primera vez que este equipo se conecta con ${host}. Compara la huella con la de tu proveedor. ¿Es tu servidor?` } },
  ];
}

/** Con una llave protegida, su frase; con una contraseña que no vale, el error. */
function authSteps(target: string, identity: string, password: string, then: Step[]): Step[] {
  if (password === "incorrecta") return [askPassword(target)];
  if (!identity.includes("frase")) return then;
  return [{ kind: "input", secret: true, prompt: info(`Frase de la llave ${identity} (no se guarda)`), then: (v) => (v ? then : [askPassword(target)]) }];
}

export function connectSteps(st: MockState, req: ServerConnectReq, password: string): Step[] {
  const name = req.name.trim();
  const target = req.target.trim();
  if (req.identity.endsWith(".pub")) throw { message: "elige la llave privada: el archivo sin «.pub»" };
  const known = st.servers.find((s) => s.name === name);
  if (known && target && known.target !== target) throw { message: `ya hay un servidor que se llama ${name}: ponle otro nombre` };
  if (known) {
    const enter = () => { st.ws.asking.delete(name); known.connection = "connected"; st.selectServer(name); };
    return authSteps(known.target, known.identity, password, [{ kind: "effect", run: enter },
      { kind: "done", lines: [ok(`✓ Conectado con ${name} (${known.target}).`)] }]);
  }
  if (!TARGET_RE.test(target)) throw { message: "di a qué servidor conectar" };
  if (!/^[a-z0-9][a-z0-9-]{0,31}$/.test(name)) throw { message: "el nombre del servidor solo puede llevar minúsculas, números y guiones" };
  const host = target.slice(target.lastIndexOf("@") + 1);
  const alias = st.ws.hosts.some((h) => h.alias === target);
  return [
    ...(alias ? [] : hostKeyAsk(host)),
    ...authSteps(target, req.identity, password, [
      { kind: "effect", run: () => register(st, name, target, req.port, req.identity) },
      { kind: "done", lines: [ok(`✓ Conectado con ${name} (${target}).`)] },
    ]),
  ];
}

export function installKeySteps(st: MockState, name: string, password: string): Step[] {
  const srv = st.server(name);
  if (srv.connection !== "connected" && !password) return [askPassword(srv.target)];
  return [
    { kind: "review", lines: [info(`Entrar en ${srv.target} sin contraseña:`), info("  • llave: ~/.ssh/copysse_ed25519"),
      info("  • se añade una línea a ~/.ssh/authorized_keys del servidor; las que haya no cambian")] },
    { kind: "confirm", id: "install_key", danger: false, question: info(`¿Añadir la llave de este equipo a ${srv.target}?`) },
    { kind: "effect", run: () => { srv.identity = "/home/mael/.ssh/copysse_ed25519"; st.ws.asking.delete(srv.name); } },
    { kind: "done", lines: [ok("✓ Llave añadida en el servidor."), ok(`✓ Comprobado: ${srv.name} ya no pide la contraseña en este equipo.`)] },
  ];
}

export function forgetSteps(st: MockState, name: string): Step[] {
  const srv = st.server(name);
  const forget = (keys: string): Step[] => [
    { kind: "review", lines: [info(`Se olvidará ${srv.name} (${srv.target}) en este equipo; ${keys === "keep" ? "las llaves de sus workspaces se conservan" : "se borran las llaves de sus workspaces guardadas aquí"}.`),
      info("  Lo que hay en el servidor no se toca.")] },
    { kind: "confirm", id: "apply", danger: false, question: info(`¿Olvidar ${srv.name} en este equipo?`) },
    { kind: "effect", run: () => st.dropServer(srv.name) },
    { kind: "done", lines: [ok(`✓ ${srv.name} olvidado en este equipo. Lo del servidor sigue igual.`)] },
  ];
  return [{ kind: "choose", question: info(`Este equipo guarda 1 de las llaves que abren lo que tienes en ${srv.name}. ¿Qué hago con ellas?`), then: forget, options: [
    { id: "keep", label: "Conservarlas", detail: "si vuelves a conectar este servidor con el mismo nombre, se abre sin la frase", recommended: true },
    { id: "remove", label: "Borrarlas", detail: "para volver a abrirlo hará falta su frase; sin ella y sin otro equipo, lo guardado se pierde", recommended: false },
  ] }];
}
