import type { ReactNode } from "react";
import { PageAside } from "../shell/Page";
import { Card } from "../ui/card";
import { NextSteps } from "./NextSteps";

export interface SummaryItem {
  label: string;
  /** Lo elegido; null = aún nada. */
  value: ReactNode;
}

interface Props {
  items: SummaryItem[];
  /** Lo que pasará después, en orden (en el otro equipo o aquí). */
  next: ReactNode[];
  nextTitle?: string;
}

/**
 * Panel lateral de un asistente: «Resumen» con lo elegido hasta ahora y «Qué pasará después». Solo se ve
 * si la ventana es ancha (PageAside): repite lo que ya está en el formulario, nunca añade nada imprescindible.
 */
export function WizardAside({ items, next, nextTitle = "Qué pasará después" }: Props) {
  return (
    <PageAside label="Resumen">
      <Card className="flex flex-col gap-4 p-5">
        <h2 className="text-[0.8125rem] font-semibold text-muted-foreground">Resumen</h2>
        <dl className="flex flex-col gap-3">
          {items.map(({ label, value }) => (
            <div key={label} className="flex min-w-0 flex-col gap-0.5">
              <dt className="text-xs text-muted-foreground">{label}</dt>
              <dd className="min-w-0 break-words text-sm font-medium">{value ?? <span className="font-normal text-muted-foreground">Sin elegir</span>}</dd>
            </div>
          ))}
        </dl>
        {next.length > 0 && <div className="border-t border-border pt-4"><NextSteps title={nextTitle} steps={next} /></div>}
      </Card>
    </PageAside>
  );
}
