import { LockKeyhole } from "lucide-react";
import { useId, useRef } from "react";
import type { OpInput } from "../../hooks/opState";
import { takeSecret } from "../../lib/secret";
import { Button } from "../ui/button";
import { Hint, Input, Label } from "../ui/input";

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
    <form className="flex flex-col gap-1.5 rounded-lg border border-primary/25 bg-primary-soft/30 px-4 py-3" aria-label="Dato pedido"
      onSubmit={(e) => { e.preventDefault(); e.stopPropagation(); send(); }}>
      <Label htmlFor={id}>{input.prompt.text}</Label>
      <div className="flex gap-2">
        <Input id={id} ref={ref} type={input.secret ? "password" : "text"} autoComplete="off" spellCheck={false} defaultValue=""
          autoFocus data-autofocus aria-describedby={input.secret ? `${id}-hint` : undefined} />
        <Button type="submit" variant="primary">Enviar</Button>
      </div>
      {input.secret && (
        <Hint id={`${id}-hint`} className="flex items-center gap-1.5">
          <LockKeyhole className="size-3" aria-hidden="true" /> Se envía una vez y el campo se vacía: no se guarda en ningún sitio.
        </Hint>
      )}
    </form>
  );
}
