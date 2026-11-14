import { createContext, useCallback, useContext, useState, type ReactNode } from "react";
import type { LineKind } from "../../bridge/types";
import { ToastItem, ToastProviderRoot, ToastViewport } from "../ui/toast";

interface Toast {
  id: number;
  kind: LineKind;
  text: string;
}

type Push = (kind: LineKind, text: string) => void;

const ToastContext = createContext<Push>(() => {});
let seq = 0;

export function useToasts(): Push {
  return useContext(ToastContext);
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([]);
  const dismiss = useCallback((id: number) => setToasts((ts) => ts.filter((t) => t.id !== id)), []);
  const push = useCallback<Push>((kind, text) => setToasts((ts) => [...ts, { id: ++seq, kind, text }]), []);
  return (
    <ToastContext.Provider value={push}>
      <ToastProviderRoot swipeDirection="right" label="Avisos">
        {children}
        {toasts.map((t) => <ToastItem key={t.id} kind={t.kind} text={t.text} onClose={() => dismiss(t.id)} />)}
        <ToastViewport />
      </ToastProviderRoot>
    </ToastContext.Provider>
  );
}
