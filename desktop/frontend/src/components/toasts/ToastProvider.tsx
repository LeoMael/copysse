import { X } from "lucide-react";
import { createContext, useCallback, useContext, useMemo, useState, type ReactNode } from "react";
import type { LineKind } from "../../bridge/types";

interface Toast {
  id: number;
  kind: LineKind;
  text: string;
}

type Push = (kind: LineKind, text: string) => void;

const ToastContext = createContext<Push>(() => {});
const TTL_MS = 5000;
let seq = 0;

export function useToasts(): Push {
  return useContext(ToastContext);
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([]);
  const dismiss = useCallback((id: number) => setToasts((ts) => ts.filter((t) => t.id !== id)), []);
  const push = useCallback<Push>((kind, text) => {
    const id = ++seq;
    setToasts((ts) => [...ts, { id, kind, text }]);
    setTimeout(() => dismiss(id), TTL_MS);
  }, [dismiss]);
  const value = useMemo(() => push, [push]);

  return (
    <ToastContext.Provider value={value}>
      {children}
      <div className="toasts" role="status" aria-live="polite">
        {toasts.map((t) => (
          <div key={t.id} className={`toast toast-${t.kind}`}>
            <span>{t.text}</span>
            <button type="button" className="icon-btn" aria-label="Cerrar aviso" onClick={() => dismiss(t.id)}>
              <X size={14} aria-hidden="true" />
            </button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  );
}
