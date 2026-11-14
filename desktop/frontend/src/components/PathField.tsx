import { FolderOpen } from "lucide-react";
import type { ReactNode } from "react";
import { errorMessage } from "../bridge/errors";
import { TextField } from "./fields";
import { useToasts } from "./toasts/ToastProvider";
import { Button } from "./ui/button";

interface Props {
  label: string;
  value: string;
  onChange: (v: string) => void;
  /** Abre el diálogo nativo (PickFile/PickDir/SaveFile). "" = cancelado. */
  onPick: () => Promise<string>;
  pickLabel?: string;
  placeholder?: string;
  disabled?: boolean;
  hint?: ReactNode;
}

export function PathField({ label, value, onChange, onPick, pickLabel = "Elegir…", placeholder, disabled, hint }: Props) {
  const toast = useToasts();
  const pick = () => onPick().then((p) => p && onChange(p), (e: unknown) => toast("error", errorMessage(e)));
  return (
    <TextField label={label} value={value} onChange={onChange} placeholder={placeholder} disabled={disabled} hint={hint}>
      <Button onClick={pick} disabled={disabled} aria-label={`${pickLabel} (${label})`}>
        <FolderOpen aria-hidden="true" /> {pickLabel}
      </Button>
    </TextField>
  );
}
