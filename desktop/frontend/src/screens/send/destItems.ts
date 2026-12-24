// A dónde se puede llevar lo marcado y qué implica (sin React: se prueba aparte).
import { FileArchive, Send, Server as ServerIcon } from "lucide-react";
import type { Server } from "../../bridge/serverTypes";
import type { ChoiceItem } from "../../components/flow/ChoiceRow";
import { lastUsedServer } from "../../hooks/serverQueries";
import type { Via, What } from "../types";

const CONNECTED = "A un workspace tuyo o suelto: eliges abajo.";
const ACCOUNT_SERVER = "Cifrada, de un solo uso y con caducidad.";

function serverText(whats: What[]): string {
  if (whats.length > 1 && whats.includes("account")) return "Todo al mismo workspace. La cuenta, de un solo uso y con caducidad.";
  return whats.includes("account") ? ACCOUNT_SERVER : CONNECTED;
}

function fileText(whats: What[]): string {
  if (whats.length > 1) return "Un archivo por cada cosa, para copiarlos tú.";
  return whats[0] === "account" ? "Cifrado con una frase de paso." : "Un archivo para copiarlo tú (USB, correo…).";
}

function sshText(whats: What[]): string {
  if (!whats.includes("account")) return "De momento, solo para la cuenta.";
  return whats.length === 1 ? "Se instala allí al momento." : "Solo lleva la cuenta: desmarca lo demás.";
}

/** Las conversaciones solas también van a un grupo; una cuenta, una skill o varias cosas, solo a un servidor tuyo. */
export function serverFor(whats: What[], servers: Server[]): boolean {
  const onlyChats = whats.every((w) => w === "chats");
  return onlyChats ? servers.length > 0 : lastUsedServer(servers) !== undefined;
}

/** Los tres destinos; el que no vale para lo marcado sale desactivado y dice por qué. */
export function destItems(whats: What[], servers: Server[]): ChoiceItem<Via>[] {
  const own = lastUsedServer(servers);
  const hasServer = serverFor(whats, servers);
  return [
    { id: "server", label: own ? `Mi servidor (${own.name})` : "Mi servidor", icon: ServerIcon, recommended: hasServer, disabled: !hasServer,
      description: hasServer ? serverText(whats) : "Aún no has conectado ninguno." },
    { id: "file", label: "Archivo", icon: FileArchive, description: fileText(whats) },
    { id: "ssh", label: "Otro equipo por SSH", icon: Send, disabled: !(whats.length === 1 && whats[0] === "account"), description: sshText(whats) },
  ];
}

/** El destino que vale: el pedido si se puede; si no, tu servidor y, sin él, un archivo. */
export function destFor(whats: What[], wanted: Via | undefined, servers: Server[]): Via {
  const ok = destItems(whats, servers).filter((i) => !i.disabled).map((i) => i.id);
  return wanted && ok.includes(wanted) ? wanted : ok[0]!;
}
