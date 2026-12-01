import { AccountGate } from "../../../components/account/AccountGate";
import { ErrorNote } from "../../../components/ErrorNote";
import { Skeleton } from "../../../components/ui/skeleton";
import { useAccountChoice } from "../../../hooks/useAccountChoice";
import { NoServer } from "../NoServer";
import type { ServerTabProps } from "../types";
import { ServerChatsPanel } from "./ServerChatsPanel";
import { useDestinations } from "./useDestinations";

/** Servidor → Conversaciones: «Dónde» (tu espacio o un grupo), lo guardado allí y lo que solo está aquí. */
export function ServerChats({ server, tool, account, team, onNavigate }: ServerTabProps) {
  const dest = useDestinations(server, team);
  const choice = useAccountChoice("hub", { tool, account });
  const current = dest.current;
  return (
    <div className="flex flex-col gap-4 fill:min-h-0 fill:flex-1">
      {dest.loading && <div role="status" aria-label="Cargando…"><Skeleton className="h-40" /></div>}
      {!dest.loading && dest.list.length === 0 && <NoServer onNavigate={onNavigate} />}
      {dest.teamsError && <ErrorNote message={`No se pudieron mirar tus grupos: ${dest.teamsError}`} todo="revisa el grupo en Grupos." />}
      {current && (
        <AccountGate choice={choice} what="subir conversaciones al servidor">
          <ServerChatsPanel key={`${current.key}/${current.server}/${choice.value?.tool}/${choice.value?.account}`}
            home={server?.name ?? ""} dest={dest} current={current} choice={choice} onNavigate={onNavigate} />
        </AccountGate>
      )}
    </div>
  );
}
