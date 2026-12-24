import { AccountGate } from "../../../components/account/AccountGate";
import { ErrorNote } from "../../../components/ErrorNote";
import { WorkspacePicker } from "../../../components/workspace/WorkspacePicker";
import { useAccountChoice } from "../../../hooks/useAccountChoice";
import { useDestinations } from "../../../hooks/useDestinations";
import { destMissing } from "../../../lib/destinations";
import { NoServer } from "../NoServer";
import type { ServerTabProps } from "../types";
import { ServerChatsPanel } from "./ServerChatsPanel";

/** Servidor → Conversaciones: «Dónde» (un workspace o un grupo), lo guardado allí y lo que solo está aquí. */
export function ServerChats({ server, tool, account, team, space, onNavigate }: ServerTabProps) {
  const dest = useDestinations(server, { team, space });
  const choice = useAccountChoice("hub", { tool, account });
  const { current } = dest;
  // Sin tu consentimiento en un grupo se puede traer: lo dice el panel.
  const ready = current && (current.team !== "" || !destMissing(current));
  return (
    <div className="flex flex-col gap-4 fill:min-h-0 fill:flex-1">
      {!dest.loading && !server && dest.list.length === 0 && <NoServer onNavigate={onNavigate} />}
      {dest.teamsError && <ErrorNote message={`No se pudieron mirar tus grupos: ${dest.teamsError}`} todo="revisa el grupo en Grupos." />}
      {!ready && <WorkspacePicker dest={dest} />}
      {ready && (
        <AccountGate choice={choice} what="subir conversaciones al servidor">
          <ServerChatsPanel key={`${current.key}/${current.server}/${choice.value?.tool}/${choice.value?.account}`}
            home={server?.name ?? ""} dest={dest} current={current} choice={choice} onNavigate={onNavigate} />
        </AccountGate>
      )}
    </div>
  );
}
