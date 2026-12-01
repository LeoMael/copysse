import { MonitorUp } from "lucide-react";
import { FlowGrid } from "../../components/flow/FlowGrid";
import { OpDialog } from "../../components/op/OpDialog";
import { ActionBar } from "../../components/shell/ActionBar";
import { Button } from "../../components/ui/button";
import type { AccountChoice } from "../../hooks/useAccountChoice";
import type { Navigate } from "../types";
import { AuthSection } from "./AuthSection";
import { ChatSection } from "./ChatSection";
import { ChecksSection } from "./ChecksSection";
import { FilesSection } from "./FilesSection";
import { HandoffAside } from "./HandoffAside";
import { HandoffDone } from "./HandoffDone";
import { hintOf } from "./handoffFields";
import { ProjectSection } from "./ProjectSection";
import { ServerSection } from "./ServerSection";
import { SnapshotSection } from "./SnapshotSection";
import { useHandoffForm } from "./useHandoffForm";

/**
 * «Pasar el trabajo al servidor» en apartados numerados: proyecto, conversación, servidor, qué se lleva, tu cuenta
 * allí, archivos extra y la comprobación. Un botón que dice lo que hace; antes, el plan y las confirmaciones.
 */
export function HandoffForm({ choice, chat, onNavigate }: { choice: AccountChoice; chat?: string; onNavigate: Navigate }) {
  const s = useHandoffForm(choice, chat);
  const tool = choice.tool?.id ?? "";
  if (s.op.state.phase === "done") return <HandoffDone started={s.op.state.handoff} result={s.op.state.result} onNavigate={onNavigate} />;
  const running = s.op.state.phase === "starting" || s.op.state.phase === "running";
  return (
    <>
      <FlowGrid>
        <ProjectSection n={1} choice={choice} s={s} />
        <ChatSection n={2} s={s} />
        <ServerSection n={3} s={s} onNavigate={onNavigate} />
        <SnapshotSection n={4} s={s} />
        <AuthSection n={5} s={s} tool={tool} account={choice.account} />
        <FilesSection n={6} s={s} />
        <ChecksSection n={7} s={s} />
      </FlowGrid>
      <ActionBar hint={hintOf(s.project, s.chat, s.server, s.plan.data, s.plan.error)}>
        <Button variant="primary" onClick={s.submit} disabled={running || !s.plan.data?.ready}>
          <MonitorUp aria-hidden="true" /> Pasar el trabajo al servidor
        </Button>
      </ActionBar>
      <HandoffAside s={s} />
      <OpDialog title="Pasar el trabajo al servidor" op={s.op} inlineDone />
      <OpDialog title="Comprobación del servidor" op={s.fix} />
    </>
  );
}
