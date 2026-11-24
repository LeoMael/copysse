import type { Check } from "../../bridge/types";
import { Callout } from "../../components/Callout";
import { isProblem, problemSummary } from "../../lib/checks";
import { countText } from "../../lib/format";

/** Qué más decir bajo el resumen: cuántos avisos se arreglan con un clic o cuántas comprobaciones fueron bien. */
function detail(checks: Check[]): string {
  const problems = checks.filter(isProblem);
  if (problems.length === 0) {
    const ok = checks.filter((c) => c.level === "ok").length;
    return `${countText(ok, "comprobación correcta", "comprobaciones correctas")}: copysse funciona bien en este equipo.`;
  }
  const fixable = problems.filter((c) => c.fixId).length;
  if (fixable === 0) return "Cada uno dice qué significa y si te afecta.";
  return `${countText(fixable, "se arregla", "se arreglan")} con un clic; los demás dicen qué significan y si te afectan.`;
}

/** Resumen del diagnóstico arriba de todo: «Todo bien.» o «3 avisos que revisar.», con una línea más. */
export function DoctorSummary({ checks }: { checks: Check[] }) {
  const ok = !checks.some(isProblem);
  return (
    <Callout tone={ok ? "ok" : "warn"} title={<span className="text-[15px] font-semibold leading-6" role="status">{ok ? "Todo bien." : `${problemSummary(checks)} que revisar.`}</span>}>
      <p className="text-[13px] leading-5 text-muted-foreground">{detail(checks)}</p>
    </Callout>
  );
}
