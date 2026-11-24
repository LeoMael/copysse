import { initialTools } from "../bridge/mock/data";
import { monogramOf, namesWith, toolMeta, toolName } from "./tools";

describe("metadatos de las herramientas", () => {
  it("nombres visibles: Antigravity, no agy; las desconocidas, con el nombre del backend", () => {
    expect(toolName("agy", "Antigravity CLI")).toBe("Antigravity");
    expect(toolName("claude")).toBe("Claude Code");
    expect(toolName("otra", "Otra CLI")).toBe("Otra CLI");
    expect(toolName("otra")).toBe("otra");
  });

  it("cada herramienta conocida tiene monograma de dos letras y un tono distinto", () => {
    const metas = ["claude", "codex", "agy", "opencode"].map((id) => toolMeta(id));
    expect(metas.every((m) => m.monogram.length === 2)).toBe(true);
    expect(new Set(metas.map((m) => m.monogram)).size).toBe(4);
    expect(new Set(metas.map((m) => m.tone)).size).toBe(4);
  });

  it("monograma de un nombre: iniciales de dos palabras o las dos primeras letras", () => {
    expect(monogramOf("Nueva Herramienta")).toBe("NH");
    expect(monogramOf("gemini")).toBe("GE");
    expect(monogramOf("")).toBe("?");
  });

  it("solo las detectadas con la capacidad, en el orden del backend", () => {
    expect(namesWith(initialTools(), "auth")).toEqual(["Claude Code", "Codex"]);
    expect(namesWith(initialTools(), "export")).toEqual(["Claude Code", "Codex", "Antigravity"]);
  });
});
