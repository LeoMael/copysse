import { FolderOpen } from "lucide-react";
import { useToasts } from "./toasts/ToastProvider";
import { errorMessage } from "../bridge/errors";
import { TextField } from "./fields";

interface Props {
  label: string;
  value: string;
  onChange: (v: string) => void;
  /** Abre el diálogo nativo (PickFile/PickDir/SaveFile). "" = cancelado. */
  onPick: () => Promise<string>;
  pickLabel?: string;
  placeholder?: string;
  disabled?: boolean;
}

export function PathField({ label, value, onChange, onPick, pickLabel = "Elegir…", placeholder, disabled }: Props) {
  const toast = useToasts();
  const pick = () =>
    onPick().then(
      (p) => p && onChange(p),
      (e: unknown) => toast("error", errorMessage(e)),
    );
  return (
    <TextField label={label} value={value} onChange={onChange} placeholder={placeholder} disabled={disabled}>
      <button type="button" className="btn" onClick={pick} disabled={disabled} aria-label={`${pickLabel} (${label})`}>
        <FolderOpen size={16} aria-hidden="true" /> {pickLabel}
      </button>
    </TextField>
  );
}
