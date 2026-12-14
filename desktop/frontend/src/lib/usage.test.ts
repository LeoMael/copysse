import type { AccountUsage, UsageWindow } from "../bridge/usageTypes";
import { findUsage, leftOf, resetText, tightest, usageTone, windowLabel, windowSentence } from "./usage";

function win(extra: Partial<UsageWindow>): UsageWindow {
  return { kind: "5h", scope: "", minutes: 300, usedPercent: 0, leftPercent: 100, resetsAt: "", renewed: false, ...extra };
}

const NOW = new Date(2026, 11, 14, 12, 0).getTime(); // lunes 14 a las 12:00, hora local

describe("límites de uso", () => {
  it("nombra cada ventana", () => {
    expect(windowLabel(win({}))).toBe("5 h");
    expect(windowLabel(win({ kind: "week", scope: "Opus" }))).toBe("Semana · Opus");
    expect(windowLabel(win({ kind: "other", minutes: 60 }))).toBe("60 min");
  });

  it("lo que queda: sin decimales, acotado y todo si ya se renovó", () => {
    expect(leftOf(win({ leftPercent: 52.7 }))).toBe(52);
    expect(leftOf(win({ leftPercent: -1 }))).toBe(0);
    expect(leftOf(win({ leftPercent: 0, renewed: true }))).toBe(100);
  });

  it("color por lo que queda", () => {
    expect(usageTone(52)).toBe("ok");
    expect(usageTone(29)).toBe("warn");
    expect(usageTone(9)).toBe("danger");
  });

  it("cuándo se renueva: hoy, mañana u otro día", () => {
    const local = (d: number, h: number) => new Date(2026, 11, d, h, 29).toISOString();
    expect(resetText(win({ resetsAt: local(14, 18) }), NOW)).toBe("Se renueva a las 18:29");
    expect(resetText(win({ resetsAt: local(15, 9) }), NOW)).toBe("Se renueva mañana a las 09:29");
    expect(resetText(win({ resetsAt: local(21, 9) }), NOW)).toMatch(/^Se renueva lun 21 a las 09:29$/);
    expect(resetText(win({ renewed: true }), NOW)).toBe("Ya se renovó");
    expect(resetText(win({}), NOW)).toBe("Sin empezar a gastar");
    expect(resetText(win({ usedPercent: 3 }), NOW)).toBe("");
  });

  it("frase para el lector de pantalla y lo más justo de una cuenta", () => {
    expect(windowSentence(win({ leftPercent: 40, usedPercent: 60 }), NOW)).toBe("5 h: queda el 40 %.");
    const u: AccountUsage = { tool: "claude", name: "2", state: "ok", live: false, canProbe: false, readAt: "", plan: "", error: "",
      windows: [win({ leftPercent: 80 }), win({ kind: "week", leftPercent: 7 })] };
    expect(tightest(u)).toBe(7);
    expect(tightest({ ...u, state: "no_data", windows: [] })).toBeNull();
    expect(findUsage([u], "claude", "2")).toBe(u);
    expect(findUsage([u], "codex", "2")).toBeUndefined();
  });
});
