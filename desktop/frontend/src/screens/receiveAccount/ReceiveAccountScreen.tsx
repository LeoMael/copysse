import { useState } from "react";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { defaultServer, useServers } from "../../hooks/serverQueries";
import { ImportFlow } from "../importFile/ImportFlow";
import type { WizardProps } from "../types";
import { ServerReceive } from "./ServerReceive";
import { SourceChoice, type ReceiveSource } from "./SourceChoice";

/**
 * Traer mi cuenta a este equipo: de un archivo (1 el archivo, 2 su frase, 3 en qué cuenta) o, si tienes
 * servidor, «Desde mi servidor» (1 la entrega, 2 su frase de entrega, 3 en qué cuenta). Un botón: Instalar.
 */
export function ReceiveAccountScreen(props: WizardProps) {
  const server = defaultServer(useServers().data);
  const [from, setFrom] = useState<ReceiveSource>(props.via === "server" && !props.path ? "server" : "file");
  const source = server ? from : "file";
  return (
    <Page size="form">
      <PageHeader title="Traer mi cuenta a este equipo" description={source === "server"
        ? "Instala aquí la sesión que dejaste en tu servidor. No necesitas navegador: solo la frase de entrega."
        : "Instala aquí la cuenta que llevaste desde otro equipo. No necesitas navegador: solo el archivo y su frase de paso."} />
      {server && <SourceChoice value={source} serverName={server.name} onChange={setFrom} />}
      {source === "server" && server ? <ServerReceive server={server} {...props} /> : <ImportFlow expected="account" {...props} />}
    </Page>
  );
}
