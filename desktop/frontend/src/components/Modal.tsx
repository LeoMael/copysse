import { useId, useRef, type KeyboardEvent, type ReactNode } from "react";
import { useFocusTrap } from "./useFocusTrap";

interface Props {
  title: string;
  /** Lo que hace Escape. Nunca debe confirmar nada. */
  onEscape: () => void;
  /** Enter no activa ningún botón (para las preguntas de confirmación). */
  blockEnter?: boolean;
  children: ReactNode;
}

export function Modal({ title, onEscape, blockEnter = false, children }: Props) {
  const ref = useRef<HTMLDivElement>(null);
  const titleId = useId();
  useFocusTrap(ref);

  const onKeyDown = (e: KeyboardEvent<HTMLDivElement>) => {
    if (e.key === "Escape") {
      e.preventDefault();
      e.stopPropagation();
      onEscape();
    } else if (e.key === "Enter" && blockEnter) {
      e.preventDefault();
    }
  };

  return (
    <div className="backdrop">
      <div ref={ref} className="modal" role="dialog" aria-modal="true" aria-labelledby={titleId} tabIndex={-1} onKeyDown={onKeyDown}>
        <h2 id={titleId} className="modal-title">
          {title}
        </h2>
        {children}
      </div>
    </div>
  );
}
