import { WizardAside } from "../../components/flow/WizardAside";

const NEXT = ["Ves qué se trae y lo confirmas.", "Se copia a este equipo; lo que ya hubiera se respalda."];

/** Panel lateral de Traer → De mi servidor (conversaciones y skills). */
export function ReceiveAside({ server, what }: { server: string | null; what: string }) {
  return <WizardAside next={NEXT} items={[{ label: "Servidor", value: server }, { label: "Qué", value: what }]} />;
}
