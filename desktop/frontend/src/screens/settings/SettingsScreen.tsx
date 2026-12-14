import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { SectionHeader } from "../../components/shell/SectionHeader";
import { useAppearance } from "../../hooks/useAppearance";
import { useLiveUsageMode } from "../../hooks/useLiveUsage";
import { AboutSection } from "./AboutSection";
import { SettingRow } from "./SettingRow";
import { DENSITY_OPTIONS, LIVE_USAGE_OPTIONS, TEXT_OPTIONS, THEME_OPTIONS } from "./settingsOptions";

/** Ajustes: cómo se ve la app en este equipo, cuándo pregunta lo que queda (se aplica al momento y se recuerda) y Acerca de. */
export function SettingsScreen() {
  const a = useAppearance();
  const [liveUsage, setLiveUsage] = useLiveUsageMode();
  return (
    <Page size="full">
      <PageHeader title="Ajustes" description="Cómo se ve y cómo se comporta copysse en este equipo. Se aplica al momento y se guarda solo aquí, sin nada de tus cuentas." />
      <div className="flex flex-col gap-10">
        <section aria-label="Apariencia" className="flex flex-col gap-3">
          <SectionHeader title="Apariencia" />
          <div className="flex flex-col border-b border-border">
            <SettingRow title="Tema" description="«Sistema» cambia solo cuando tu equipo pasa de claro a oscuro." value={a.theme} options={THEME_OPTIONS} onChange={a.setTheme} />
            <SettingRow title="Tamaño del texto" description="Agranda toda la ventana: letra, botones y espacios." value={a.text} options={TEXT_OPTIONS} onChange={a.setText} />
            <SettingRow title="Densidad" description="Cuánto espacio queda entre filas, tarjetas y apartados." value={a.density} options={DENSITY_OPTIONS} onChange={a.setDensity} />
          </div>
        </section>
        <section aria-label="Lo que te queda" className="flex flex-col gap-3">
          <SectionHeader title="Lo que te queda" />
          <div className="flex flex-col border-b border-border">
            <SettingRow title="Consultar Antigravity" description="Antigravity no apunta lo que le queda: hay que preguntárselo, con la sesión de la cuenta. No gasta cuota y no deja nada en tu carpeta ni en tu historial."
              value={liveUsage} options={LIVE_USAGE_OPTIONS} onChange={setLiveUsage} />
          </div>
        </section>
        <AboutSection />
      </div>
    </Page>
  );
}
