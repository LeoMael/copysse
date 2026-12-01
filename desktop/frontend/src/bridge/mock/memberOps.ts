// Guiones simulados de lo que hace un miembro en este equipo: crear su llave ssh (si no tiene ninguna) para
// pasársela a quien administra el servidor, y salir de un grupo (quitar su servidor, nunca borrar el almacén).
// Pista: con la opción `noSshKey` el equipo empieza sin llave. Nunca hay una llave privada.
import type { SSHKeyInfo } from "../teamTypes";
import type { Line } from "../types";
import type { Step } from "./runner";
import type { MockState } from "./state";

const info = (text: string): Line => ({ kind: "info", text });

/** La llave de ejemplo: no es una llave real. */
export const MOCK_SSH_KEY: SSHKeyInfo = { found: true, path: "/home/mael/.ssh/id_ed25519.pub", type: "ssh-ed25519",
  public: "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIEjEmPlOdEpRuEbAnOeSuNaLlAvErEaL0123456789 copysse" };

const DEDICATED: SSHKeyInfo = { ...MOCK_SSH_KEY, path: "/home/mael/.ssh/copysse_ed25519.pub" };

function keyLines(k: SSHKeyInfo, created: boolean): Line[] {
  return [...(created ? [{ kind: "ok" as const, text: `✓ Llave creada: ${k.path}` }] : []), info(k.public),
    info(`Es tu llave pública (${k.path}): pásasela a quien administra el servidor del grupo para que te añada. La privada, sin .pub, no sale nunca de este equipo.`)];
}

export function sshKeyCreateSteps(st: MockState): Step[] {
  if (st.sshKey.found) return [{ kind: "done", lines: keyLines(st.sshKey, false) }];
  return [
    { kind: "review", lines: [info("Crear en este equipo la llave ssh dedicada ~/.ssh/copysse_ed25519 (ed25519, sin frase)."),
      info("  La privada se queda en este equipo; la pública es la que se pasa a quien administra el servidor.")] },
    { kind: "confirm", danger: false, question: info("No hay llave ssh en este equipo. ¿Crear la llave dedicada ~/.ssh/copysse_ed25519?") },
    { kind: "effect", run: () => { st.sshKey = { ...DEDICATED }; } },
    { kind: "done", lines: keyLines(DEDICATED, true) },
  ];
}

const KEY_STAYS = "Tu llave ssh sigue en el servidor del grupo hasta que quien lo administra la quite: pídeselo.";

export function teamLeaveSteps(st: MockState, server: string): Step[] {
  const srv = st.servers.find((s) => s.name === server.trim());
  if (!srv?.team) throw { message: `${server} no es el servidor de un grupo: quítalo en Servidor → Estado` };
  const team = srv.team;
  const leave = () => {
    st.servers = st.servers.filter((s) => s.name !== srv.name);
    st.teams = st.teams.filter((t) => t.team !== team);
    delete st.teamChats[team];
  };
  return [
    { kind: "review", lines: [info(`Saldrás del grupo ${team} en este equipo: se olvida su servidor ${srv.name} (${srv.target}) y se borran la llave del grupo y tu consentimiento.`),
      info("  Las conversaciones que ya trajiste del grupo se quedan en este equipo."), info(`  ${KEY_STAYS}`)] },
    { kind: "confirm", danger: false, question: info(`¿Salir del grupo ${team} en este equipo? Se borran el registro de ${srv.name} y la llave del grupo; las conversaciones que ya trajiste se quedan.`) },
    { kind: "effect", run: leave },
    { kind: "done", lines: [{ kind: "ok", text: `✓ Saliste del grupo ${team} en este equipo: ${srv.name} olvidado (1 llave borrada).` }, info(KEY_STAYS)] },
  ];
}
