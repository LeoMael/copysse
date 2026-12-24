import type { LucideIcon } from "lucide-react";
import type { ReactNode } from "react";
import { Button } from "../../../components/ui/button";
import { Card } from "../../../components/ui/card";

interface Props {
  title: string;
  icon: LucideIcon;
  /** Por qué no se pudo mirar esta parte. */
  error?: string;
  action: { label: string; run: () => void };
  children: ReactNode;
}

/** Una parte del resumen: qué es, cuánto hay y a dónde ir. */
export function SummaryCard({ title, icon: Icon, error, action, children }: Props) {
  return (
    <Card role="region" aria-label={title} className="flex flex-col gap-3 px-5 py-4">
      <div className="flex items-center gap-2.5">
        <Icon aria-hidden="true" className="size-4 text-muted-foreground" />
        <h2 className="text-[0.9375rem] font-semibold">{title}</h2>
        <Button size="sm" variant="ghost" className="-mr-2 ml-auto text-primary-text" onClick={action.run}>{action.label}</Button>
      </div>
      {error ? <p className="text-[0.8125rem] text-danger">No se pudo mirar: {error}</p> : <div className="flex flex-col gap-1.5 text-[0.8125rem]">{children}</div>}
    </Card>
  );
}
