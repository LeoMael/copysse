import { FileInput, Server as ServerIcon } from "lucide-react";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { Skeleton } from "../../components/ui/skeleton";
import { Tabs, type TabItem } from "../../components/ui/tabs";
import { useServers } from "../../hooks/serverQueries";
import { ImportFlow } from "../importFile/ImportFlow";
import type { KnownKind } from "../importFile/fileKind";
import type { ReceiveTab, ScreenProps, What } from "../types";
import { ReceiveFromServer } from "./ReceiveFromServer";

/** Lo que se espera del archivo según con qué se llegó (sin él, cualquiera: copysse lo reconoce). */
const EXPECTED: Partial<Record<What, KnownKind>> = { account: "account", chats: "conversations", skills: "extensions" };

/** Traer: conversaciones, skills o una cuenta, de tu servidor o de un archivo. Sin servidor empieza en el archivo. */
export function ReceiveScreen(props: ScreenProps) {
  const servers = useServers();
  const items: TabItem<ReceiveTab>[] = [
    { id: "server", label: "De mi servidor", icon: ServerIcon, content: <ReceiveFromServer servers={servers.data} {...props} /> },
    { id: "file", label: "De un archivo", icon: FileInput, content: <ImportFlow expected={props.what && EXPECTED[props.what]} {...props} /> },
  ];
  const start = props.path ? "file" : props.tab ?? (servers.data?.length === 0 ? "file" : "server");
  return (
    <Page size="form">
      <PageHeader title="Traer" description="Una cuenta, conversaciones o skills a este equipo. copysse reconoce qué es." />
      {servers.loading && !props.path && !props.tab
        ? <div role="status" aria-label="Cargando…" className="flex flex-col gap-3"><Skeleton className="h-10" /><Skeleton className="h-40" /></div>
        : <Tabs label="De dónde traerlo" items={items} initial={start} />}
    </Page>
  );
}
