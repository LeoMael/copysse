import { createContext, useContext, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { usePortalSlot } from "../../hooks/usePortalSlot";

/**
 * Ancho de una pantalla. Todas comparten el mismo contenedor (ancho máximo, centrado en ventanas muy anchas).
 * - "full": listas y paneles, a todo el ancho del contenedor.
 * - "form": formularios y asistentes, en una columna legible (~768 px). Si la pantalla tiene panel lateral
 *   (PageAside) y hay sitio, va a la derecha de la columna; si no, la columna se centra: no queda un hueco.
 */
export type PageSize = "form" | "full";

/**
 * El contenedor de todas las pantallas. `@container/page` mide el sitio para el panel lateral. `relative`:
 * los inputs ocultos de Radix (radio, select) se posicionan dentro de la pantalla, que se desplaza con
 * <main>; sin un antecesor posicionado desplazaban la ventana entera. Ninguna sección lo repite.
 */
const PAGE_CONTAINER = "@container/page relative mx-auto w-full max-w-[1200px] px-8 pt-7 pb-8 max-sm:px-4 max-sm:pt-5";

// Con panel lateral (hueco no vacío) y sitio (≥ 960 px de contenido): dos columnas, formulario a la
// izquierda y el panel fijo (sticky) a la derecha. Sin panel o sin sitio: la columna centrada.
// (Clases enteras, sin componer: Tailwind solo genera las que ve escritas.)
const FORM_LAYOUT = [
  "mx-auto w-full max-w-[768px]",
  "@min-[960px]/page:has-[[data-page-aside]:not(:empty)]:grid",
  "@min-[960px]/page:has-[[data-page-aside]:not(:empty)]:max-w-none",
  "@min-[960px]/page:has-[[data-page-aside]:not(:empty)]:grid-cols-[minmax(0,768px)_minmax(240px,1fr)]",
  "@min-[960px]/page:has-[[data-page-aside]:not(:empty)]:gap-8",
].join(" ");
const ASIDE_SLOT = "hidden self-start sticky top-6 @min-[960px]/page:block empty:hidden";

const AsideSlot = createContext<HTMLElement | null>(null);

export function Page({ size, children }: { size: PageSize; children: ReactNode }) {
  return (
    <div className={PAGE_CONTAINER}>
      {size === "form" ? <FormLayout>{children}</FormLayout> : <div className="flex flex-col" data-page-size="full">{children}</div>}
    </div>
  );
}

function FormLayout({ children }: { children: ReactNode }) {
  const { slot, attach } = usePortalSlot(ASIDE_SLOT, "data-page-aside");
  return (
    <div className={FORM_LAYOUT} data-page-size="form">
      <AsideSlot.Provider value={slot}>
        <div className="flex min-w-0 flex-col">{children}</div>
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
