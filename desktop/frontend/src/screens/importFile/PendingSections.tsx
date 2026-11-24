import { FlowSection } from "../../components/flow/FlowSection";

/** Lo que falta después de elegir el archivo, en gris: el usuario ve el camino entero desde el principio. */
export function PendingSections({ titles, from }: { titles: string[]; from: number }) {
  return titles.map((title, i) => <FlowSection key={title} n={from + i} title={title} status="pending" />);
}
