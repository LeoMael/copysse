import { ChevronRight } from "lucide-react";
import { Collapsible as Co } from "radix-ui";
import type { ReactNode } from "react";
import { cn } from "../../lib/cn";

interface Props {
  label: ReactNode;
  children: ReactNode;
  defaultOpen?: boolean;
  open?: boolean;
  onOpenChange?: (v: boolean) => void;
  className?: string;
}

/** Sección plegable con su disparador ("Opciones avanzadas", "Detalles"…). Plegada por omisión. */
export function Disclosure({ label, children, defaultOpen, open, onOpenChange, className }: Props) {
  return (
    <Co.Root defaultOpen={defaultOpen} open={open} onOpenChange={onOpenChange} className={cn("flex flex-col", className)}>
      <Co.Trigger className="group inline-flex w-fit items-center gap-1.5 rounded-md py-1 text-[0.8125rem] font-medium text-muted-foreground hover:text-foreground">
        <ChevronRight className="size-3.5 transition-transform group-data-[state=open]:rotate-90" aria-hidden="true" />
        {label}
      </Co.Trigger>
      <Co.Content className="pt-3">{children}</Co.Content>
    </Co.Root>
  );
}
