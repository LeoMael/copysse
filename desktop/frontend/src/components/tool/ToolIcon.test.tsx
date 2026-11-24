import { render } from "@testing-library/react";
import { ToolIcon } from "./ToolIcon";
import { ToolLabel } from "./ToolLabel";

const icon = (el: HTMLElement) => el.querySelector("[data-tool-tone]") as HTMLElement;

describe("ToolIcon: identidad de cada herramienta, sin logotipos", () => {
  it.each([
    ["claude", "CC", "claude"],
    ["codex", "CX", "codex"],
    ["agy", "AG", "agy"],
    ["opencode", "OC", "opencode"],
  ])("%s: monograma %s y su propio tono", (tool, monogram, tone) => {
    const { container } = render(<ToolIcon tool={tool} />);
    expect(icon(container)).toHaveTextContent(monogram);
    expect(icon(container)).toHaveAttribute("data-tool-tone", tone);
    expect(icon(container)).toHaveAttribute("aria-hidden", "true");
  });

  it("una herramienta desconocida usa el nombre del backend y el tono neutro", () => {
    const { container } = render(<ToolIcon tool="nueva" name="Nueva Herramienta" />);
    expect(icon(container)).toHaveTextContent("NH");
    expect(icon(container)).toHaveAttribute("data-tool-tone", "other");
  });

  it("ToolLabel: el nombre visible (no el id) y «experimental» junto a él", () => {
    const { container } = render(<ToolLabel tool={{ id: "agy", name: "Antigravity CLI", experimental: true }} />);
    expect(container).toHaveTextContent(/^AGAntigravityexperimental$/);
  });
});
