import { ArrowDownToLine, ArrowUpFromLine, KeyRound, MessagesSquare, Stethoscope, Users, Wrench, type LucideIcon } from "lucide-react";
import type { Caps, Check, Tool } from "../../bridge/types";
import { Page, PageHeader } from "../../components/shell/PageHeader";
import type { SetupItem } from "../../bridge/setupTypes";
import { useChecks, useSetupPlan, useTools } from "../../hooks/queries";
import { resolveTool } from "../../hooks/useToolAccount";
import { problemSummary } from "../../lib/checks";
import { ImportAnyFile } from "../importFile/ImportAnyFile";
import { setupReady } from "../setup/SetupNotice";
import type { ScreenId, WizardProps } from "../types";
import { TaskCard } from "./TaskCard";

interface Task {
  screen: ScreenId;
  icon: LucideIcon;
  title: string;
  desc: string;
  cap?: keyof Caps;
}

function moveTasks(name: string): Task[] {
  return [
    { screen: "sendAccount", icon: KeyRound, title: "Llevar mi cuenta a otro equipo", desc: `Para usar ${name} en otro PC`, cap: "auth" },
    { screen: "sendChats", icon: ArrowUpFromLine, title: "Llevar conversaciones a otro equipo", desc: "Para continuar un chat en otro PC", cap: "export" },
    { screen: "receiveAccount", icon: ArrowDownToLine, title: "Traer mi cuenta a este equipo", desc: "Tienes un archivo de cuenta de otro equipo", cap: "auth" },
    { screen: "receiveChats", icon: MessagesSquare, title: "Traer conversaciones a este equipo", desc: "Tienes un archivo de conversaciones", cap: "import" },
  ];
}

function localTasks(name: string, checks: Check[] | undefined, setup: SetupItem[] | undefined): Task[] {
  return [
    { screen: "accounts", icon: Users, title: "Mis cuentas", desc: `Varias cuentas de ${name}`, cap: "accounts" },
    { screen: "doctor", icon: Stethoscope, title: "Diagnóstico", desc: checks ? problemSummary(checks) : "Comprobando…" },
    { screen: "setup", icon: Wrench, title: "Preparar este equipo", desc: setup && setupReady(setup) ? "Listo" : "Todo lo necesario, de una vez" },
  ];
}

function Section({ title, tasks, tool, cols, onGo }: { title: string; tasks: Task[]; tool: Tool | undefined; cols: string; onGo: (t: Task) => void }) {
  return (
    <section aria-label={title} className="flex flex-col gap-3">
      <h2 className="text-[13px] font-semibold text-muted-foreground">{title}</h2>
      <ul className={`grid gap-3 ${cols}`}>
        {tasks.map((t) => {
          const off = t.cap !== undefined && !!tool && !tool.caps[t.cap];
          return (
            <li key={t.screen}>
              <TaskCard icon={t.icon} title={t.title} desc={off ? `${tool?.name} no lo permite` : t.desc} disabled={off}
                compact={cols.includes("3")} onClick={() => onGo(t)} />
            </li>
          );
        })}
      </ul>
    </section>
  );
}

export function HomeScreen({ tool: toolId, onNavigate }: WizardProps) {
  const tools = useTools().data;
  const tool = tools ? resolveTool(tools, toolId) : undefined;
  const checks = useChecks().data;
  const setup = useSetupPlan().data;
  const name = tool?.name ?? "tu herramienta";
  const go = (t: Task) => onNavigate({ screen: t.screen, tool: tool?.id });
  return (
    <Page wide>
      <PageHeader title="¿Qué quieres hacer?" description={`Lleva tu cuenta o tus conversaciones de ${name} a otro equipo, o tráelas a este.`} />
      <div className="flex flex-col gap-8">
        <section aria-label="Importar archivo">
          <ImportAnyFile tool={tool?.id} onNavigate={onNavigate} big />
        </section>
        <Section title="Entre equipos" tasks={moveTasks(name)} tool={tool} cols="sm:grid-cols-2" onGo={go} />
        <Section title="Este equipo" tasks={localTasks(name, checks, setup)} tool={tool} cols="sm:grid-cols-3" onGo={go} />
      </div>
    </Page>
  );
}
