// Guiones simulados de Servidor → Estado. Pistas para probar a mano: un administrador con «sin-huella» falla como
// un servidor cuya huella no está en known_hosts; uno que no es root@ pide la contraseña de sudo (op:input
// secreto). La frase del espacio y la de sudo se comprueban y se descartan: nunca se guardan.
import type { ServerSetupReq, ServerUseReq } from "../serverTypes";
import type { Check, Line } from "../types";
import type { Step } from "./runner";
import { initialServerChecks } from "./serverData";
import type { MockState } from "./state";

const info = (text: string): Line => ({ kind: "info", text });
const TARGET_RE = /^[\w.-]+@[\w.-]+$/;
const MIN_PASSPHRASE = 12;

function checkPhrase(p: string): void {
  if (p.length < MIN_PASSPHRASE) throw { message: `la frase de paso debe tener al menos ${MIN_PASSPHRASE} caracteres` };
}

const hostOf = (target: string) => target.slice(target.lastIndexOf("@") + 1);
const nameFor = (host: string) => host.split(".")[0]!.toLowerCase().replace(/[^a-z0-9]/g, "-").slice(0, 32) || "servidor";

function setupReview(admin: string, target: string, user: string): Step {
  return { kind: "review", lines: [
    info(`Preparar ${target} para copysse, conectando una vez como ${admin}:`),
    info(`  • crear (o revisar) el usuario ${user}: sin contraseña, sin sudo, carpeta 0700`),
    info("  • poner tu llave ssh en ~/.ssh/authorized_keys (0600) y crear el almacén (0700)"),
    info("  • llave de este equipo: /home/mael/.ssh/copysse_ed25519"),
    { kind: "danger", text: `Orden como root: ssh -- ${admin} sudo -S -p '' sh -c '<script>' setup provision ${user} .copysse-hub 'ssh-ed25519 AAAA… copysse'` },
  ] };
}

function register(st: MockState, name: string, target: string): void {
  st.servers.push({ name, target, hubDir: "~/.copysse-hub", default: !st.servers.some((s) => !s.team), spaces: ["personal"], team: "" });
  st.serverChecks[name] = initialServerChecks(target).map((c) => (c.fixId ? { ...c, level: "ok", fixId: "", fixLabel: "", detail: "" } : c));
}

export function sudoStep(admin: string, then: Step[]): Step[] {
  if (admin.startsWith("root@")) return then;
  return [{ kind: "input", prompt: info("Contraseña de sudo del administrador en el servidor (solo se usa ahora y no se guarda)"), secret: true,
    then: (value) => (value ? then : [{ kind: "error", lines: [{ kind: "error", text: "sudo: se necesita una contraseña" }] }]) }];
}

export function serverSetupSteps(st: MockState, req: ServerSetupReq, passphrase: string): Step[] {
  const admin = req.admin.trim();
  if (!TARGET_RE.test(admin)) throw { message: "escribe el administrador del servidor (usuario@equipo)" };
  checkPhrase(passphrase);
  if (admin.includes("sin-huella")) {
    return [{ kind: "error", lines: [{ kind: "error", text: `no se pudo conectar con el servidor: la huella del servidor no está en known_hosts o ha cambiado: conéctate una vez con «ssh ${admin}» y compruébala (copysse nunca la acepta por ti)` }] }];
  }
  const user = req.user || "copysse";
  const target = `${user}@${hostOf(admin)}`;
  const name = req.name.trim() || nameFor(hostOf(admin));
  return [
    setupReview(admin, target, user),
    { kind: "confirm", danger: true, question: { kind: "danger", text: `Se ejecutará como root en ${admin} la orden de arriba: crea o repara el usuario ${user}. ¿Seguir?` } },
    ...sudoStep(admin, [
      { kind: "install" },
      { kind: "effect", run: () => register(st, name, target) },
      { kind: "done", lines: [
        { kind: "ok", text: `✓ Usuario ${user} creado (/bin/bash, carpeta /home/${user})` },
        { kind: "ok", text: "✓ Llave añadida a authorized_keys" },
        { kind: "ok", text: `✓ Creado tu espacio en ${name} (${target}).` },
        info("La frase de paso no se guarda: la necesitarás en cada equipo nuevo."),
        info(`Desde ahora copysse entra como ${target}; nunca como el administrador.`),
      ] },
    ]),
  ];
}

export function serverUseSteps(st: MockState, req: ServerUseReq, passphrase: string): Step[] {
  const { name, target } = req;
  if (req.identity.endsWith(".pub")) throw { message: "elige la llave privada: el archivo sin «.pub»" };
  if (!/^[a-z0-9][a-z0-9-]{0,31}$/.test(name)) throw { message: "el nombre del servidor solo puede llevar minúsculas, números y guiones" };
  if (!TARGET_RE.test(target)) throw { message: "escribe tu usuario en el servidor (usuario@equipo)" };
  checkPhrase(passphrase);
  if (st.servers.some((s) => s.name === name)) throw { message: `ya hay un servidor ${name}` };
  return [
    { kind: "effect", run: () => { register(st, name, target); st.serverUsers[name] = "shared"; } },
    { kind: "done", lines: [{ kind: "ok", text: `✓ Conectado a tu espacio en ${name} (${target}).` }] },
  ];
}

export function serverRemoveSteps(st: MockState, name: string, purge: boolean): Step[] {
  const srv = st.server(name);
  const forget = () => {
    st.servers = st.servers.filter((s) => s.name !== srv.name);
    if (srv.default && st.servers[0]) st.servers[0].default = true;
  };
  return [
    { kind: "review", lines: [info(`Se olvidará ${srv.name} (${srv.target}) en este equipo: su registro y las llaves de sus espacios.`),
      ...(purge ? [{ kind: "danger" as const, text: `Y se BORRARÁ ${srv.hubDir} del servidor, con todo lo que hay dentro.` }] : [])] },
    { kind: "confirm", danger: false, question: info(`¿Quitar el servidor ${srv.name} de este equipo?`) },
    ...(purge ? [{ kind: "confirm" as const, danger: true, question: { kind: "danger" as const,
      text: `Se borrará ${srv.hubDir} en ${srv.target} con todas las conversaciones y entregas, también para tus otros equipos. ¿Seguro?` } }] : []),
    { kind: "install" },
    { kind: "effect", run: forget },
    { kind: "done", lines: [{ kind: "ok", text: `✓ Servidor ${srv.name} quitado de este equipo (1 llave borrada).` },
      ...(purge ? [{ kind: "ok" as const, text: "✓ Almacén borrado del servidor." }] : [])] },
  ];
}

/** Los niveles de una comprobación son también tipos de línea. */
const checkLine = (c: Check): Line => ({ kind: c.level, text: c.title });

export function serverCheckSteps(st: MockState, name: string): Step[] {
  const srv = st.server(name);
  const checks = st.serverChecks[srv.name] ?? [];
  const fix = checks.find((c) => c.fixId);
  if (!fix) return [{ kind: "done", lines: checks.map(checkLine) }];
  const after = checks.map((c): Check => (c === fix
    ? { ...c, level: "ok", title: `${srv.hubDir} solo es accesible por tu usuario (0700/0600)`, detail: "", fixId: "", fixLabel: "" } : c));
  return [
    { kind: "review", lines: checks.map(checkLine) },
    { kind: "ask", question: info(`¿Quitar los permisos del grupo y de otros en ${srv.hubDir} (chmod -R go-rwx)?`), then: (yes) => (yes
      ? [{ kind: "effect", run: () => { st.serverChecks[srv.name] = after; } },
        { kind: "done", lines: [...after.map(checkLine), { kind: "ok", text: "✓ Permisos del almacén corregidos." }] }]
      : [{ kind: "done", lines: checks.map(checkLine) }]) },
  ];
}
