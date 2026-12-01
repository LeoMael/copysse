import type { ExtItem } from "../../bridge/extTypes";
import { createMockBridge } from "../../bridge/mock";
import { initialAccounts } from "../../bridge/mock/data";
import { initialExtItems } from "../../bridge/mock/extData";
import { presenceOf, presenceText } from "./extPresence";
import { bySource, clashing, extId, limitsText, matchesExt, NO_FILTER, sortExts, whyNotCopyable, whyNotRemovable } from "./extView";

const items = initialExtItems();
const find = (name: string, account = "personal"): ExtItem => items.find((x) => x.name === name && x.account === account)!;

describe("extensiones en palabras del usuario", () => {
  it("dice por qué no se puede borrar o copiar", () => {
    expect(whyNotRemovable(find("desplegar"))).toBe("");
    expect(whyNotRemovable(find("pdf"))).toBe("es de un plugin");
    expect(whyNotRemovable({ ...find("github"), removable: true })).toContain("solo borra skills");
    expect(limitsText(find("pdf"), new Set())).toBe("No se puede copiar, enviar ni borrar: es de un plugin.");
    expect(whyNotRemovable(find("instructions"))).toContain("instrucciones");
    expect(whyNotCopyable(find("pdf"), new Set())).toBe("es de un plugin");
  });

  it("la que está en la cuenta y en el equipo no se puede copiar: el motor no sabría cuál", () => {
    const own = find("migraciones", "principal");
    const shared: ExtItem = { ...own, account: "", scope: "machine" };
    const other: ExtItem = { ...own, account: "trabajo" };
    const clashes = clashing([own, shared], initialAccounts());
    expect([...clashes].sort()).toEqual([extId(own), extId(shared)].sort());
    expect(whyNotCopyable(own, clashes)).toContain("en la cuenta y en el equipo");
    // En otra cuenta que no es la principal, la del equipo sí se puede (se lee con la principal).
    expect([...clashing([other, shared], initialAccounts())]).toEqual([extId(other)]);
    expect(clashing(items, initialAccounts()).size).toBe(0);
  });

  it("filtra y ordena: favoritas, tuyas y lo demás", () => {
    expect(items.filter((x) => matchesExt(x, { ...NO_FILTER, query: "VPS" })).map((x) => x.name)).toEqual(["desplegar", "desplegar"]);
    expect(items.filter((x) => matchesExt(x, { ...NO_FILTER, kind: "agent" })).map((x) => x.name)).toEqual(["tester"]);
    const sorted = sortExts([find("pdf"), find("resumen"), { ...find("tester"), favorite: true }]);
    expect(sorted.map((x) => x.name)).toEqual(["tester", "resumen", "pdf"]);
  });

  it("agrupa por cuenta, lo del equipo aparte", () => {
    expect(bySource([find("resumen"), find("notas-agy", ""), find("tester")]).map((s) => [s.key, s.items.length])).toEqual([["claude/personal", 2], ["agy/", 1]]);
  });

  it("en qué otras cuentas está: igual, distinta o falta", async () => {
    const m = await createMockBridge({ delayMs: 0 }).ExtMatrix("");
    const place = (c: { tool: string; account: string }) => `${c.tool}/${c.account}`;
    expect(presenceText(presenceOf(find("desplegar"), m)!, place)).toBe("Distinta en claude/trabajo · Falta en 2 sitios más");
    expect(presenceText(presenceOf(find("revisar-pr"), m)!, place)).toBe("Igual en claude/trabajo y codex/principal · Falta en agy/");
    expect(presenceText(presenceOf(find("tester"), m)!, place)).toBe("Solo está aquí");
    expect(presenceOf(find("pdf"), m)).toBeNull();
  });
});
