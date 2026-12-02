import { CopyButton } from "../../components/CopyButton";
import { SectionHeader } from "../../components/shell/SectionHeader";
import { REPO_URL } from "./settingsOptions";

const ROW = "grid gap-1 border-t border-border py-4 @min-[52rem]/page:grid-cols-[minmax(14rem,1fr)_minmax(0,2.6fr)] @min-[52rem]/page:items-center @min-[52rem]/page:gap-8";

/** Acerca de: versión, licencia y dónde está el código (el enlace se copia; copysse nunca abre el navegador solo). */
export function AboutSection() {
  return (
    <section aria-label="Acerca de" className="flex flex-col gap-3">
      <SectionHeader title="Acerca de" description="copysse lleva conversaciones, skills y cuentas de agentes de programación de un equipo a otro." />
      <dl className="flex flex-col border-b border-border text-sm">
        <div className={ROW}>
          <dt className="font-semibold">Versión</dt>
          <dd className="font-mono">{__APP_VERSION__}</dd>
        </div>
        <div className={ROW}>
          <dt className="font-semibold">Licencia</dt>
          <dd>MIT: puedes usarlo, copiarlo y cambiarlo libremente.</dd>
        </div>
        <div className={ROW}>
          <dt className="font-semibold">Código</dt>
          <dd className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-2">
            <code className="min-w-0 [overflow-wrap:anywhere]">{REPO_URL}</code>
            <CopyButton text={REPO_URL} label="Copiar enlace" />
          </dd>
        </div>
      </dl>
    </section>
  );
}
