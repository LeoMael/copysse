import { useEffect, useRef, type ReactNode } from "react";

interface Props {
  title: string;
  description?: ReactNode;
  /** Al cambiar de paso el foco va al título, para que el lector de pantalla diga dónde estás. */
  focusOnMount?: boolean;
}

/** Título del paso actual de un asistente. */
export function StepHeading({ title, description, focusOnMount = false }: Props) {
  const ref = useRef<HTMLHeadingElement>(null);
  useEffect(() => { if (focusOnMount) ref.current?.focus(); }, [focusOnMount]);
  return (
    <div className="mb-3 flex flex-col gap-0.5">
      <h2 ref={ref} tabIndex={-1} className="text-[15px] font-semibold leading-6 tracking-[-0.01em] outline-none">{title}</h2>
      {description && <p className="text-[13px] text-muted-foreground">{description}</p>}
    </div>
  );
}
