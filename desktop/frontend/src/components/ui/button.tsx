import { cva, type VariantProps } from "class-variance-authority";
import { Slot } from "radix-ui";
import type { ComponentProps } from "react";
import { cn } from "../../lib/cn";

// Deshabilitado con colores propios (--disabled), no con opacidad: con opacidad el primario se ve lavado
// en oscuro y el texto pierde contraste. El anillo de foco se ve siempre (separado del botón).
const FILLED_DISABLED = "disabled:bg-disabled disabled:text-disabled-foreground disabled:shadow-none";

export const buttonVariants = cva(
  "inline-flex shrink-0 items-center justify-center gap-2 whitespace-nowrap rounded-md font-medium select-none " +
    "transition-[background-color,border-color,color,box-shadow] duration-100 " +
    "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-ring " +
    "disabled:pointer-events-none [&_svg]:pointer-events-none [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        primary: cn("bg-primary text-primary-foreground shadow-xs hover:bg-primary-hover", FILLED_DISABLED),
        secondary: cn("border border-input bg-surface text-foreground shadow-xs hover:bg-surface-muted", FILLED_DISABLED, "disabled:border-border"),
        ghost: "text-foreground hover:bg-surface-muted disabled:text-disabled-foreground",
        danger: cn("bg-danger text-white shadow-xs hover:bg-danger-hover", FILLED_DISABLED),
        link: "h-auto! min-h-8 min-w-0 shrink whitespace-normal px-0 text-left text-primary-text underline-offset-4 hover:underline disabled:text-disabled-foreground",
      },
      size: {
        sm: "h-8 px-3 text-[0.8125rem] [&_svg]:size-3.5",
        md: "h-9 px-4 text-sm [&_svg]:size-4",
        lg: "h-10 px-5 text-sm [&_svg]:size-4",
        icon: "size-8 [&_svg]:size-4",
      },
    },
    defaultVariants: { variant: "secondary", size: "md" },
  },
);

export type ButtonProps = ComponentProps<"button"> & VariantProps<typeof buttonVariants> & { asChild?: boolean };

export function Button({ className, variant, size, asChild = false, type = "button", ...props }: ButtonProps) {
  const Comp = asChild ? Slot.Root : "button";
  return <Comp type={asChild ? undefined : type} data-variant={variant ?? "secondary"} className={cn(buttonVariants({ variant, size }), className)} {...props} />;
}
