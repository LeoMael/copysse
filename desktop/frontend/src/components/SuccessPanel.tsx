import { CircleCheck } from "lucide-react";
import type { ReactNode } from "react";

interface Props {
  title: string;
  children?: ReactNode;
  /** Pasos siguientes, en orden. */
  next?: string[];
  nextTitle?: string;
  actions?: ReactNode;
}

export function SuccessPanel({ title, children, next = [], nextTitle = "Y ahora", actions }: Props) {
  return (
    <section className="success" aria-label="Terminado">
      <h2 className="success-title">
        <CircleCheck size={28} aria-hidden="true" /> {title}
      </h2>
      {children}
      {next.length > 0 && (
        <>
          <h3>{nextTitle}</h3>
          <ol className="next-steps">
            {next.map((s) => (
              <li key={s}>{s}</li>
            ))}
          </ol>
        </>
      )}
      {actions && <div className="actions actions-start">{actions}</div>}
    </section>
  );
}
