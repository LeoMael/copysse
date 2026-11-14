import { ArrowLeft, ArrowRight } from "lucide-react";
import { useEffect, useRef, type ReactNode } from "react";

interface Props {
  title: string;
  steps: string[];
  current: number;
  children: ReactNode;
  onBack?: () => void;
  onNext?: () => void;
  nextLabel?: string;
  nextDisabled?: boolean;
}

/** Marco de un asistente: pasos numerados y visibles, Atrás y Siguiente. */
export function Wizard({ title, steps, current, children, onBack, onNext, nextLabel = "Siguiente", nextDisabled }: Props) {
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => heading.current?.focus(), [current]);
  return (
    <div className="screen wizard">
      <header className="screen-head"><h1>{title}</h1></header>
      <ol className="stepper" aria-label="Pasos">
        {steps.map((s, i) => (
          <li key={s} className={i < current ? "step-done" : undefined} aria-current={i === current ? "step" : undefined}>
            <span className="step-num" aria-hidden="true">{i + 1}</span> {s}
          </li>
        ))}
      </ol>
      <section className="wizard-body" aria-labelledby="wizard-step">
        <h2 id="wizard-step" ref={heading} tabIndex={-1} className="step-title">
          <span className="step-count">Paso {current + 1} de {steps.length}</span> {steps[current]}
        </h2>
        {children}
      </section>
      {(onBack || onNext) && (
        <footer className="wizard-nav">
          {onBack && <button type="button" className="btn" onClick={onBack}><ArrowLeft size={16} aria-hidden="true" /> Atrás</button>}
          {onNext && (
            <button type="button" className="btn btn-primary" onClick={onNext} disabled={nextDisabled}>
              {nextLabel} <ArrowRight size={16} aria-hidden="true" />
            </button>
          )}
        </footer>
      )}
    </div>
  );
}
