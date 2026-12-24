import { ArrowDownToLine, Puzzle } from "lucide-react";
import { useState, type ReactNode } from "react";
import type { RemoteExt } from "../../../bridge/extTypes";
import type { Server } from "../../../bridge/serverTypes";
import { EmptyState } from "../../../components/EmptyState";
import { ErrorNote } from "../../../components/ErrorNote";
import { PluginField } from "../../../components/ext/PluginField";
import { FlowStack } from "../../../components/flow/FlowGrid";
import { FlowSection } from "../../../components/flow/FlowSection";
import { useDone } from "../../../components/flow/useDone";
import { CheckField } from "../../../components/form/CheckField";
import { OpDialog } from "../../../components/op/OpDialog";
import { ActionBar } from "../../../components/shell/ActionBar";
import { Button } from "../../../components/ui/button";
import { Skeleton } from "../../../components/ui/skeleton";
import { useRemoteExts } from "../../../hooks/extQueries";
import { useOperation } from "../../../hooks/useOperation";
import { countText } from "../../../lib/format";
import { NoOwnServer } from "../../server/NoOwnServer";
import { FromPlace } from "../FromPlace";
import { ReceiveAside } from "../ReceiveAside";
import type { ReceiveFlowProps } from "../types";
import { InstallTarget, useInstallTarget } from "./InstallTarget";
import { PickRemote } from "./PickRemote";
import { SkillsInstalled } from "./SkillsInstalled";

const REPLACE_HINT = "Lo de aquí se guarda en un respaldo. Sin marcar, las que aquí son distintas no se tocan.";

function Hint({ chosen, replace }: { chosen: RemoteExt[]; replace: boolean }) {
  if (chosen.length === 0) return <>Marca al menos una skill.</>;
  const kept = replace ? 0 : chosen.filter((x) => x.status !== "server_only").length;
  return <>{countText(chosen.length, "skill marcada", "skills marcadas")}{kept > 0 && `; ${kept} ya ${kept === 1 ? "está" : "están"} aquí con otro contenido o al día`}. Antes lo confirmas.</>;
}

function ReceiveForm({ server, space, picker, onDone, exts, tool, account, onNavigate }: ReceiveFlowProps & { server: Server; space: string; picker: ReactNode }) {
  const list = useRemoteExts(server.name, space);
  const op = useOperation();
  const target = useInstallTarget(tool, account);
  const [refs, setRefs] = useState<string[]>(exts ?? []);
  const [replace, setReplace] = useState(false);
  const [allowPlugin, setPlugin] = useState(false);
  useDone(op.state.phase === "done", onDone);
  if (op.state.phase === "done") return <SkillsInstalled result={op.state.result} onHome={{ label: "Volver a la lista", run: () => { setRefs([]); op.reset(); } }} />;
  const all = list.data?.exts ?? [];
  const chosen = all.filter((x) => refs.includes(x.ref));
  const status = chosen.length > 0 ? "done" : "pending";
  const pull = () => void op.run((b) => b.StartExtPull({ server: server.name, space, refs: chosen.map((x) => x.ref), fav: false, all: false, ...target.to, replace, allowPlugin }));
  return (
    <>
      <FlowSection n={2} title="Cuáles" status={chosen.length > 0 ? "done" : "active"} description={`Las que guardaste en ${server.name}. Ver una no la instala.`}>
        {picker}
        <ErrorNote message={list.error} todo="comprueba en Servidor → Estado que responde." />
        {list.loading && <div role="status" aria-label="Mirando el servidor…"><Skeleton className="h-40" /></div>}
        {list.data && all.length === 0 && <EmptyState bare icon={<Puzzle />} title="Aún no hay skills guardadas allí." />}
        {all.length > 0 && <PickRemote server={server.name} exts={all} refs={refs} onRefs={setRefs} />}
      </FlowSection>
      <FlowStack>
        <FlowSection n={3} title="Dónde se instala" status={status}><InstallTarget t={target} /></FlowSection>
        <FlowSection n={4} title="Si aquí ya está" status={status}>
          <CheckField label="Reemplazar lo que aquí es distinto" checked={replace} onChange={setReplace} hint={REPLACE_HINT} />
          <PluginField exts={chosen} checked={allowPlugin} onChange={setPlugin} />
        </FlowSection>
      </FlowStack>
      <ActionBar hint={<Hint chosen={chosen} replace={replace} />}>
        <Button variant="primary" disabled={chosen.length === 0 || op.state.phase !== "idle"} onClick={pull}>
          <ArrowDownToLine aria-hidden="true" /> {chosen.length > 0 ? `Traer ${countText(chosen.length, "skill", "skills")}` : "Traer"}
        </Button>
      </ActionBar>
      <Button size="sm" variant="link" className="w-fit px-0" onClick={() => onNavigate({ screen: "server", tab: "skills", space })}>Ver todo lo guardado en el servidor</Button>
      <ReceiveAside server={server.name} what={chosen.length > 0 ? countText(chosen.length, "skill", "skills") : "Skills"} />
      <OpDialog title="Traer skills del servidor" op={op} inlineDone />
    </>
  );
}

/** Traer → De mi servidor → Skills: cuáles (con lo que ejecuta código a la vista), dónde y si se reemplaza. */
export function ReceiveSkills(props: ReceiveFlowProps) {
  const { server, onNavigate } = props;
  if (!server) return <NoOwnServer onNavigate={onNavigate}>Las skills van a un workspace tuyo, no a los grupos.</NoOwnServer>;
  return (
    <FromPlace n={2} title="Cuáles" server={server} kind="skill" space={props.space}>
      {(space, picker) => <ReceiveForm {...props} server={server} space={space} picker={picker} />}
    </FromPlace>
  );
}
