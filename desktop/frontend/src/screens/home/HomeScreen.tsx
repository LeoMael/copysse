import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { SectionHeader } from "../../components/shell/SectionHeader";
import { ImportAnyFile } from "../importFile/ImportAnyFile";
import type { ScreenProps } from "../types";
import { HomeAttention } from "./HomeAttention";
import { HomeLatest } from "./HomeLatest";
import { HomeWorking } from "./HomeWorking";

/** Inicio: lo que pide atención, lo que trabaja en el servidor, seguir lo último y soltar un archivo. */
export function HomeScreen({ onNavigate }: ScreenProps) {
  return (
    <Page size="full">
      <PageHeader title="Inicio" description="Lo que pide atención y por dónde seguir." />
      <div className="flex flex-col gap-8">
        {/* Con sitio, dos columnas (lo último, debajo a lo ancho si hay tres cosas) y, con más, una por cosa. */}
        <div className="grid items-start gap-8 @min-[62rem]/page:grid-cols-2 @min-[62rem]/page:gap-6 @min-[62rem]/page:*:nth-3:col-span-full
          @min-[92rem]/page:grid-cols-[repeat(auto-fit,minmax(27rem,1fr))] @min-[92rem]/page:*:nth-3:col-span-1">
          <section aria-label="Pide atención" className="flex min-w-0 flex-col gap-3">
            <SectionHeader title="Pide atención" />
            <HomeAttention onNavigate={onNavigate} />
          </section>
          <HomeWorking onNavigate={onNavigate} />
          <HomeLatest onNavigate={onNavigate} />
        </div>
        <section aria-label="Traer un archivo"><ImportAnyFile onNavigate={onNavigate} /></section>
      </div>
    </Page>
  );
}
