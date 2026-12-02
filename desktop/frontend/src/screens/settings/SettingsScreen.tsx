import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { SectionHeader } from "../../components/shell/SectionHeader";
import { useAppearance } from "../../hooks/useAppearance";
import { AboutSection } from "./AboutSection";
import { SettingRow } from "./SettingRow";
import { DENSITY_OPTIONS, TEXT_OPTIONS, THEME_OPTIONS } from "./settingsOptions";

/** Ajustes: cómo se ve la app en este equipo (se aplica al momento y se recuerda) y Acerca de. */
export function SettingsScreen() {
  const a = useAppearance();
  return (
    <Page size="full">
      <PageHeader title="Ajustes" description="Cómo se ve copysse en este equipo. Se aplica al momento y se guarda solo aquí, sin nada de tus cuentas." />
      <div className="flex flex-col gap-10">
        <section aria-label="Apariencia" className="flex flex-col gap-3">
          <SectionHeader title="Apariencia" />
          <div className="flex flex-col border-b border-border">
            <SettingRow title="Tema" description="«Sistema» cambia solo cuando tu equipo pasa de claro a oscuro." value={a.theme} options={THEME_OPTIONS} onChange={a.setTheme} />
            <SettingRow title="Tamaño del texto" description="Agranda toda la ventana: letra, botones y espacios." value={a.text} options={TEXT_OPTIONS} onChange={a.setText} />
            <SettingRow title="Densidad" description="Cuánto espacio queda entre filas, tarjetas y apartados." value={a.density} options={DENSITY_OPTIONS} onChange={a.setDensity} />
          </div>
        </section>
        <AboutSection />
      </div>
    </Page>
  );
}
