import type { ComponentProps } from "react";
import { cn } from "../../lib/cn";

export function Card({ className, ...props }: ComponentProps<"div">) {
  return <div className={cn("rounded-lg border border-border bg-surface shadow-xs", className)} {...props} />;
}

export function CardHeader({ className, ...props }: ComponentProps<"div">) {
  return <div className={cn("flex flex-col gap-1 px-5 pt-5", className)} {...props} />;
}

export function CardTitle({ className, ...props }: ComponentProps<"h2">) {
  return <h2 className={cn("text-[0.9375rem] font-semibold leading-6 tracking-[-0.01em]", className)} {...props} />;
}

export function CardDescription({ className, ...props }: ComponentProps<"p">) {
  return <p className={cn("text-[0.8125rem] text-muted-foreground", className)} {...props} />;
}

export function CardContent({ className, ...props }: ComponentProps<"div">) {
  return <div className={cn("flex flex-col gap-4 p-5", className)} {...props} />;
}

export function CardFooter({ className, ...props }: ComponentProps<"div">) {
  return <div className={cn("flex items-center justify-end gap-2 border-t border-border px-5 py-3", className)} {...props} />;
}

/** Un apartado con título dentro de una tarjeta, separado del siguiente por una línea. */
export function CardSection({ title, className, children, ...props }: ComponentProps<"section"> & { title: string }) {
  return (
    <section className={cn("flex flex-col gap-3 border-b border-border px-5 py-5 last:border-b-0", className)} aria-label={title} {...props}>
      <h2 className="text-[0.8125rem] font-semibold text-muted-foreground">{title}</h2>
      {children}
    </section>
  );
}
