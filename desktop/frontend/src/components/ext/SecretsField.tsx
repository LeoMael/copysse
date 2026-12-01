import type { RefObject } from "react";
import { Callout } from "../Callout";
import { PassphrasePair } from "../flow/PassphrasePair";
import type { PassphraseInput } from "../flow/usePassphrasePair";
import { CheckField } from "../form/CheckField";
import { PasswordField } from "../form/PasswordField";

interface Props {
  checked: boolean;
  onChange: (v: boolean) => void;
  hint: string;
  /** Con ella, los valores van cifrados con una frase nueva (un archivo). */
  create?: PassphraseInput;
  /** Con ella, se pide la frase con la que se guardaron. */
  open?: RefObject<HTMLInputElement | null>;
}

/** «Con los secretos»: apagado por defecto; llevarlos es una acción de peligro que se confirma aparte. */
export function SecretsField({ checked, onChange, hint, create, open }: Props) {
  return (
    <div className="flex flex-col gap-3">
      <CheckField label="Con los secretos" checked={checked} onChange={onChange} hint={hint} />
      {checked && (
        <Callout tone="danger" title="Quien los tenga puede usarlos">
          <p>Llévalos solo si de verdad los necesitas allí. Antes verás cuáles son y lo confirmarás.</p>
        </Callout>
      )}
      {checked && create && (
        <>
          <PassphrasePair first={create.p1} second={create.p2} onChange={create.onPassphrase} />
          {create.error && <p role="alert" className="text-[0.8125rem] text-danger">{create.error}</p>}
        </>
      )}
      {checked && open && <PasswordField label="Frase de paso" inputRef={open} hint="La que se puso al guardar el archivo con los secretos." />}
    </div>
  );
}
