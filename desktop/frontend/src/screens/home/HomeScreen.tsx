import { Download, KeyRound, MessagesSquare, Stethoscope, Upload, Users, type LucideIcon } from "lucide-react";
import { useBridge } from "../../bridge/context";
import type { Caps, Check, Tool } from "../../bridge/types";
import { ExperimentalBadge } from "../../components/ExperimentalBadge";
import { SelectField } from "../../components/fields";
import { useLoad } from "../../hooks/useLoad";
import { problemSummary } from "../../lib/checks";
import { ImportAnyFile } from "../importFile/ImportAnyFile";
import type { Navigate, ScreenId } from "../types";

interface Card {
  screen: ScreenId;
  icon: LucideIcon;
  title: string;
  desc: string;
  cap?: keyof Caps;
}

function cards(name: string, checks: Check[] | undefined): Card[] {
  return [
    { screen: "sendAccount", icon: KeyRound, title: "Llevar mi cuenta a otro equipo", desc: `Para usar ${name} en otro PC sin volver a iniciar sesión`, cap: "auth" },
    { screen: "receiveAccount", icon: Download, title: "Traer mi cuenta a este equipo", desc: "Tienes un archivo .copysse-auth de otro equipo", cap: "auth" },
    { screen: "sendChats", icon: Upload, title: "Llevar conversaciones a otro equipo", desc: "Para continuar un chat en otro PC", cap: "export" },
    { screen: "receiveChats", icon: MessagesSquare, title: "Traer conversaciones a este equipo", desc: "Tienes un archivo .copysse", cap: "import" },
    { screen: "accounts", icon: Users, title: "Mis cuentas", desc: `Varias cuentas de ${name} en este equipo`, cap: "accounts" },
    { screen: "doctor", icon: Stethoscope, title: "Diagnóstico", desc: checks ? problemSummary(checks) : "Comprobando…" },
  ];
}

interface Props {
  tool: string;
  onTool: (id: string) => void;
  onNavigate: Navigate;
}

export function HomeScreen({ tool, onTool, onNavigate }: Props) {
  const bridge = useBridge();
  const tools = useLoad(() => bridge.Tools(), "tools").data ?? [];
  const checks = useLoad(() => bridge.DoctorChecks(), "checks").data;
  const detected = tools.filter((t) => t.detected);
  const current: Tool | undefined = detected.find((t) => t.id === tool) ?? detected[0];

  return (
    <div className="screen">
      <header className="screen-head home-head">
        <h1>¿Qué quieres hacer?</h1>
        <div className="toolbar">
          <SelectField label="Herramienta" value={current?.id ?? ""} onChange={onTool}
            options={detected.map((t) => ({ value: t.id, label: t.experimental ? `${t.name} · experimental` : t.name }))} />
          {current?.experimental && <ExperimentalBadge />}
        </div>
      </header>
      <section className="import-home" aria-label="Importar archivo">
        <ImportAnyFile tool={current?.id} onNavigate={onNavigate} big />
      </section>
      <ul className="home-cards">
        {cards(current?.name ?? "tu herramienta", checks).map((c) => {
          const off = c.cap !== undefined && !current?.caps[c.cap];
          return (
            <li key={c.screen}>
              <button type="button" className="home-card" disabled={off} onClick={() => onNavigate({ screen: c.screen, tool: current?.id })}>
                <c.icon size={30} aria-hidden="true" />
                <span className="home-card-title">{c.title}</span>
                <span className="home-card-desc">{off ? `${current?.name ?? "Esta herramienta"} no lo permite` : c.desc}</span>
              </button>
            </li>
          );
        })}
      </ul>
    </div>
  );
}
