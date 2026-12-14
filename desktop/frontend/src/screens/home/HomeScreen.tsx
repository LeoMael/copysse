import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { SectionHeader } from "../../components/shell/SectionHeader";
import { ImportAnyFile } from "../importFile/ImportAnyFile";
import type { ScreenProps } from "../types";
import { HomeAttention } from "./HomeAttention";
import { HomeLatest } from "./HomeLatest";
import { HomeUsage } from "./HomeUsage";
import { HomeWorking } from "./HomeWorking";

/** Inicio: lo que les queda a las cuentas, lo que pide atención, lo que trabaja en el servidor, seguir lo último y soltar un archivo. */
export function HomeScreen({ onNavigate }: ScreenProps) {
  return (
    <Page size="full">
      <PageHeader title="Inicio" description="Lo que te queda, lo que pide atención y por dónde seguir." />
      <div className="mb-8"><HomeUsage onNavigate={onNavigate} /></div>
      {/* Con sitio, dos columnas que se llenan por separado: a la izquierda lo que pide atención y lo del servidor; a la
          derecha, lo último y soltar un archivo. Sin sitio, una, en ese mismo orden. */}
      <div className="grid items-start gap-8 @min-[62rem]/page:grid-cols-2 @min-[62rem]/page:gap-x-6">
        <div className="flex min-w-0 flex-col gap-8">
          <section aria-label="Pide atención" className="flex min-w-0 flex-col gap-3">
            <SectionHeader title="Pide atención" />
            <HomeAttention onNavigate={onNavigate} />
          </section>
          <HomeWorking onNavigate={onNavigate} />
        </div>
        <div className="flex min-w-0 flex-col gap-8">
          <HomeLatest onNavigate={onNavigate} />
          <section aria-label="Traer un archivo"><ImportAnyFile onNavigate={onNavigate} /></section>
        </div>
      </div>
    </Page>
  );
}
