import { Check, ChevronDown } from "lucide-react";
import { Select as S } from "radix-ui";
import type { ComponentProps, ReactNode } from "react";
import { cn } from "../../lib/cn";

export const Select = S.Root;
export const SelectValue = S.Value;
export const SelectGroup = S.Group;

export function SelectTrigger({ className, children, ...props }: ComponentProps<typeof S.Trigger>) {
  return (
    <S.Trigger className={cn(
      "flex h-9 w-full items-center justify-between gap-2 rounded-md border border-input bg-surface px-3 text-sm shadow-xs",
      "data-[placeholder]:text-muted-foreground hover:border-muted-foreground/40 disabled:cursor-not-allowed disabled:opacity-50",
      "[&>span]:truncate [&>span]:text-left",
      className,
    )} {...props}>
      {children}
      <S.Icon asChild><ChevronDown className="size-4 shrink-0 text-muted-foreground" aria-hidden="true" /></S.Icon>
    </S.Trigger>
  );
}

export function SelectContent({ className, children, ...props }: ComponentProps<typeof S.Content>) {
  return (
    <S.Portal>
      <S.Content position="popper" sideOffset={4} className={cn(
        "relative z-50 max-h-[min(var(--radix-select-content-available-height),22.5rem)] min-w-[var(--radix-select-trigger-width)]",
        "overflow-hidden rounded-lg border border-border bg-surface p-1 shadow-md animate-in",
        className,
      )} {...props}>
        <S.Viewport>{children}</S.Viewport>
      </S.Content>
    </S.Portal>
  );
}

export function SelectItem({ className, children, hint, ...props }: ComponentProps<typeof S.Item> & { hint?: ReactNode }) {
  return (
    <S.Item className={cn(
      "relative flex w-full cursor-default select-none items-center gap-2 rounded-md py-1.5 pl-2 pr-8 text-sm outline-none",
      "data-[highlighted]:bg-surface-muted data-[disabled]:pointer-events-none data-[disabled]:opacity-50",
      className,
    )} {...props}>
      <S.ItemText>{children}</S.ItemText>
      {hint && <span className="ml-auto text-xs text-muted-foreground">{hint}</span>}
      <S.ItemIndicator className="absolute right-2 flex items-center"><Check className="size-4 text-primary" aria-hidden="true" /></S.ItemIndicator>
    </S.Item>
  );
}

export function SelectLabel({ className, ...props }: ComponentProps<typeof S.Label>) {
  return <S.Label className={cn("px-2 py-1 text-xs font-medium text-muted-foreground", className)} {...props} />;
}
