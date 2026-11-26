import { useState } from "react";
import type { TeamEntry } from "../../bridge/teamTypes";
import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { useTeams } from "../../hooks/serverQueries";
import type { WizardProps } from "../types";
import { TeamCreateForm } from "./TeamCreateForm";
import { TeamJoinForm } from "./TeamJoinForm";
import { TeamOverview } from "./TeamOverview";

type Mode = { kind: "list" } | { kind: "create" } | { kind: "join"; team?: TeamEntry };

/**
 * Grupo: tus grupos (con su consentimiento, sus miembros y sus conversaciones), y los asistentes «Crear un grupo»
 * y «Unirme a un grupo». Mientras se crea o se une (o al ver el éxito), la pantalla se queda en el asistente.
 */
export function TeamScreen({ onNavigate }: WizardProps) {
  const teams = useTeams();
  const [mode, setMode] = useState<Mode>({ kind: "list" });
  const back = () => setMode({ kind: "list" });
  const known = teams.data ?? [];
  if (mode.kind === "create") {
    return (
      <Page size="form">
        <PageHeader title="Crear un grupo" description="Para pasaros conversaciones entre personas, cifradas, por vuestro servidor SSH." />
        <TeamCreateForm teams={known} onCancel={back} onDone={back} onNavigate={onNavigate} />
      </Page>
    );
  }
  if (mode.kind === "join") {
    return (
      <Page size="form">
        <PageHeader title="Unirme a un grupo" description="Con el nombre y la frase que te dio quien lo creó, y tu llave ya añadida por quien administra el servidor." />
        <TeamJoinForm teams={known} initial={mode.team} onCancel={back} onDone={back} onNavigate={onNavigate} />
      </Page>
    );
  }
  return (
    <Page size="full">
      <TeamOverview teams={teams} onCreate={() => setMode({ kind: "create" })} onJoin={(team) => setMode({ kind: "join", team })} onNavigate={onNavigate} />
    </Page>
  );
}
