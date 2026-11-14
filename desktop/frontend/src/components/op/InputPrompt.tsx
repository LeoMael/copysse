import { useId, useRef } from "react";
import type { OpInput } from "../../hooks/opState";
import { takeSecret } from "../../lib/secret";

interface Props {
  input: OpInput;
  onSubmit: (value: string) => void;
}

/**
 * Dato que pide la herramienta (op:input). Campo NO controlado: el valor vive solo en el DOM,
 * se lee al enviar, el campo se vacía en el acto y nunca pasa por el estado de React.
 */
export function InputPrompt({ input, onSubmit }: Props) {
  const ref = useRef<HTMLInputElement>(null);
  const id = useId();
  const send = () => {
    const value = takeSecret(ref);
    if (!value.trim()) return ref.current?.focus();
    onSubmit(value);
  };
  return (
    <form className="confirm" aria-label="Dato pedido" onSubmit={(e) => { e.preventDefault(); send(); }}>
      <div className="field">
        <label htmlFor={id}>{input.prompt.text}</label>
        <input id={id} ref={ref} type={input.secret ? "password" : "text"} autoComplete="off" spellCheck={false} defaultValue=""
          autoFocus data-autofocus aria-describedby={input.secret ? `${id}-hint` : undefined} />
        {input.secret && <p id={`${id}-hint`} className="hint">Se envía una vez y el campo se vacía: no se guarda en ningún sitio.</p>}
      </div>
      <div className="actions actions-start">
        <button type="submit" className="btn btn-primary">Enviar</button>
      </div>
    </form>
  );
}
