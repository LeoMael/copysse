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
      <div className="flex flex-col gap-8">
        <SetupPanel onLater={() => onNavigate({ screen: "home" })} />
        <DeviceName />
        <DoctorPanel />
      </div>
    </Page>
  );
}
