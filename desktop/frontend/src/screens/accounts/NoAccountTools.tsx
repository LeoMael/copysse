import { Stethoscope, Users } from "lucide-react";
import { EmptyState } from "../../components/EmptyState";
import { Button } from "../../components/ui/button";

/** Ninguna herramienta detectada admite varias cuentas: qué significa y dónde mirarlo. */
export function NoAccountTools({ onDoctor }: { onDoctor: () => void }) {
  return (
    <EmptyState icon={<Users />} title="Ninguna herramienta de este equipo admite varias cuentas."
      action={<Button onClick={onDoctor}><Stethoscope aria-hidden="true" />Ver el diagnóstico</Button>}>
      copysse gestiona cuentas de Claude Code, Codex y Antigravity. Si ya tienes alguna instalada, el diagnóstico de Este equipo te dice por qué no la encuentra.
    </EmptyState>
  );
}
