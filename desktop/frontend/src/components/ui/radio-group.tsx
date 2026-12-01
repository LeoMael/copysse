import { RadioGroup as R } from "radix-ui";
import { useId, type ComponentProps, type ReactNode } from "react";
import { cn } from "../../lib/cn";
import { Badge } from "./badge";

export function RadioGroup({ className, ...props }: ComponentProps<typeof R.Root>) {
  return <R.Root className={cn("grid gap-2", className)} {...props} />;
}

/** El círculo del radio (solo visual: el elemento accesible es el botón de Radix). */
function Dot() {
  return (
    <span aria-hidden="true" className={cn(
      "mt-0.5 flex size-4 shrink-0 items-center justify-center rounded-full border border-input bg-surface transition-colors",
      "group-data-[state=checked]:border-primary group-data-[state=checked]:bg-primary",
    )}>
      <span className="size-1.5 rounded-full bg-primary-foreground opacity-0 group-data-[state=checked]:opacity-100" />
    </span>
  );
}

interface CardProps {
  value: string;
  title: ReactNode;
  recommended?: boolean;
  icon?: ReactNode;
  disabled?: boolean;
  /** Recibe el foco al aparecer (p. ej., la opción recomendada de una pregunta). */
  autoFocus?: boolean;
  /** Aviso amarillo en el borde (opción con riesgo). */
  tone?: "warn";
  children?: ReactNode;
  className?: string;
}

/**
 * Opción grande de tipo radio: título, explicación y, si toca, «Recomendado». Todo el texto forma
 * parte del nombre accesible (aria-labelledby), como en una etiqueta que envuelve el radio.
 */
export function RadioCard({ value, title, recommended, icon, disabled, autoFocus, tone, children, className }: CardProps) {
  const id = useId();
  return (
    <R.Item value={value} disabled={disabled} autoFocus={autoFocus} data-autofocus={autoFocus || undefined}
      aria-labelledby={children ? `${id}-t ${id}-d` : `${id}-t`}
      className={cn(
        "group flex w-full items-start gap-3 rounded-lg border border-border bg-surface p-3.5 text-left",
        "transition-[border-color,background-color,box-shadow] hover:border-input hover:bg-surface-muted/60",
        "disabled:cursor-not-allowed disabled:opacity-55",
        "data-[state=checked]:border-primary data-[state=checked]:bg-primary-soft/40 data-[state=checked]:ring-1 data-[state=checked]:ring-primary",
        tone === "warn" && "data-[state=checked]:border-warning data-[state=checked]:bg-warning-soft/50 data-[state=checked]:ring-warning",
        className,
      )}>
      <Dot />
      {icon && <span className="mt-px shrink-0 text-muted-foreground group-data-[state=checked]:text-primary [&_svg]:size-4.5">{icon}</span>}
      <span className="flex min-w-0 flex-1 flex-col gap-0.5">
        <span id={`${id}-t`} className="flex flex-wrap items-center gap-2 text-sm font-medium leading-5">
          {title}
          {recommended && <Badge tone="accent">Recomendado</Badge>}
        </span>
        {children && <span id={`${id}-d`} className="text-[0.8125rem] leading-5 text-muted-foreground">{children}</span>}
      </span>
    </R.Item>
  );
}
