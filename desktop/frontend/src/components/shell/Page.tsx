import { createContext, useContext, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { usePortalSlot } from "../../hooks/usePortalSlot";
import { cn } from "../../lib/cn";

/**
 * Cómo se reparte el ancho de una pantalla. Todas usan el de la ventana, con un margen que crece con ella (--gutter).
 * - "full": listas y paneles; cada uno decide sus columnas.
 * - "form": formularios y asistentes. Los apartados (FlowGrid) van en una o dos columnas y, si la pantalla tiene panel
 *   lateral (PageAside) y hay sitio, a la derecha.
 */
export type PageSize = "form" | "full";

/**
 * El contenedor de todas las pantallas: se desplaza dentro de <main>. `@container/page` mide el sitio. `relative`: los
 * inputs ocultos de Radix (radio, select) se posicionan dentro de lo que se desplaza; sin un antecesor posicionado
 * desplazaban la ventana entera. El tope (240 rem) solo se nota por encima de 4K.
 */
const SCROLL = "h-full overflow-x-hidden overflow-y-auto [scrollbar-gutter:stable]";
const CONTAINER = "@container/page relative mx-auto w-full max-w-[240rem] px-(--gutter) pt-7 pb-8 max-sm:pt-5";

// Con panel lateral (hueco no vacío) y sitio (≥ 60 rem de contenido): el formulario y, a la derecha, el panel fijo.
// (Clases enteras, sin componer: Tailwind solo genera las que ve escritas.)
const FORM_LAYOUT = [
  "@min-[60rem]/page:has-[[data-page-aside]:not(:empty)]:grid",
  "@min-[60rem]/page:has-[[data-page-aside]:not(:empty)]:grid-cols-[minmax(0,1fr)_clamp(16rem,24%,28rem)]",
  "@min-[60rem]/page:has-[[data-page-aside]:not(:empty)]:gap-8",
].join(" ");
const ASIDE_SLOT = "hidden self-start sticky top-6 @min-[60rem]/page:block empty:hidden";

const AsideSlot = createContext<HTMLElement | null>(null);

interface Props {
  size: PageSize;
  /** Llena el alto de la ventana si lo hay: la cabecera se queda y lo de debajo se desplaza por dentro. */
  fill?: boolean;
  children: ReactNode;
}

export function Page({ size, fill = false, children }: Props) {
  return (
    <div data-page-scroll="" className={cn(SCROLL, fill && "fill:[scrollbar-gutter:auto]")}>
      <div data-page="" className={cn(CONTAINER, fill && "fill:flex fill:h-full fill:flex-col fill:pt-5 fill:pb-0")}>
        {size === "form" ? <FormLayout>{children}</FormLayout>
          : <div className={cn("flex flex-col", fill && "fill:min-h-0 fill:flex-1")} data-page-size="full">{children}</div>}
      </div>
    </div>
  );
}

function FormLayout({ children }: { children: ReactNode }) {
  const { slot, attach } = usePortalSlot(ASIDE_SLOT, "data-page-aside");
  return (
    <div className={FORM_LAYOUT} data-page-size="form">
      <AsideSlot.Provider value={slot}>
        <div className="@container/form flex min-w-0 flex-col">{children}</div>
      </AsideSlot.Provider>
      <div ref={attach} className="contents" />
    </div>
  );
}

/**
 * Panel lateral de una pantalla de formulario (p. ej., el resumen de lo elegido). Puede declararse en
 * cualquier parte de la pantalla: se pinta a la derecha de la columna y solo cuando hay sitio, así que no
 * puede llevar nada imprescindible que no esté también en el formulario.
 */
export function PageAside({ label, children }: { label: string; children: ReactNode }) {
  const slot = useContext(AsideSlot);
  if (!slot) return null;
  return createPortal(<aside aria-label={label} className="flex flex-col gap-4 pb-4">{children}</aside>, slot);
}
