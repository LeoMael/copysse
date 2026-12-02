import { Page } from "../../components/shell/Page";
import { PageHeader } from "../../components/shell/PageHeader";
import { DoctorPanel } from "../doctor/DoctorPanel";
import { SetupPanel } from "../setup/SetupPanel";
import type { ScreenProps } from "../types";
import { DeviceName } from "./DeviceName";

/** Este equipo: lo que falta por preparar (si falta algo, lo primero), cómo se llama y el diagnóstico con sus arreglos. */
export function DeviceScreen({ onNavigate }: ScreenProps) {
  return (
    <Page size="full">
      <PageHeader title="Este equipo" description="Lo que copysse necesita aquí y qué tal está, con lo que se arregla con un clic." />
      {/* Con sitio, dos columnas; la del diagnóstico, más ancha, que suele ser la más larga: así las dos acaban más parejas. */}
      <div className="grid items-start gap-8 @min-[66rem]/page:grid-cols-[minmax(0,1fr)_minmax(0,1.3fr)] @min-[66rem]/page:gap-6">
        <div className="flex min-w-0 flex-col gap-8">
          <SetupPanel onLater={() => onNavigate({ screen: "home" })} />
          <DeviceName />
        </div>
        <DoctorPanel />
      </div>
    </Page>
  );
}
