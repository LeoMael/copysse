import { describe, expect, it } from "vitest";
import { trashExpiry } from "./trash";

describe("papelera", () => {
  it("dice la verdad sobre cuándo se borra", () => {
    const now = Date.now();
    const at = (ms: number) => new Date(now + ms).toISOString();
    expect(trashExpiry({ expiresAt: at(3 * 86_400_000), problem: "" }, now)).toMatch(/^caduca /);
    expect(trashExpiry({ expiresAt: at(-1000), problem: "" }, now)).toBe("ya caducó: se borra al abrir la app otro día");
    expect(trashExpiry({ expiresAt: at(-1000), problem: "incompleta" }, now)).toBe("no caduca sola");
    expect(trashExpiry({ expiresAt: "", problem: "" }, now)).toBe("no caduca sola");
  });
});
