import { StatusDot } from "../../components/ui/status-dot";
import type { AccountStatus } from "../../lib/accounts";
import { cn } from "../../lib/cn";

interface Props {
  status: AccountStatus;
  /** Id del panel de ayuda; sin él no hay «¿Qué hago?». */
  helpId?: string;
  helpOpen?: boolean;
  onHelp?: () => void;
}

/** Estado de una cuenta en una línea: un punto de color y el texto; si hace falta, «¿Qué hago?». */
export function AccountStatusLine({ status, helpId, helpOpen, onHelp }: Props) {
  return (
    <div className="flex min-w-0 flex-wrap items-center gap-x-2.5 gap-y-0.5 text-[0.8125rem] leading-5">
      <span className="inline-flex min-w-0 items-center gap-2">
        <StatusDot tone={status.tone} />
        <span className={cn(status.tone === "warn" ? "font-medium text-warning-foreground" : "text-muted-foreground")}>{status.label}</span>
      </span>
      {helpId && (
        <button type="button" aria-expanded={helpOpen} aria-controls={helpId} onClick={onHelp}
          className="rounded-sm text-[0.78125rem] font-medium text-primary-text underline-offset-2 hover:underline">
          ¿Qué hago?
        </button>
      )}
    </div>
  );
}
