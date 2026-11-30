import { formatDate } from "./format";
import { memberText, versionsText } from "./stored";

describe("lo guardado en el servidor, en palabras", () => {
  it("quién y desde qué equipo", () => {
    expect(memberText("mael@fedora-pc")).toBe("mael desde fedora-pc");
    expect(memberText("ana@casa@mac")).toBe("ana@casa desde mac");
    expect(memberText("mael")).toBe("mael");
  });

  it("cuántas versiones se guardan", () => {
    expect(versionsText({ versions: 1 })).toBe("1 versión");
    expect(versionsText({ versions: 3 })).toBe("3 versiones");
  });

  it("la fecha completa; lo que no es una fecha, tal cual", () => {
    expect(formatDate("2026-11-26T12:00:00Z")).toMatch(/26 nov 2026/);
    expect(formatDate("")).toBe("");
  });
});
