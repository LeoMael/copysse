import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { initialAccounts, initialTools } from "../../bridge/mock/data";
import type { Caps } from "../../bridge/types";
import { groupAccounts, type AccountGroup, type AccountRef } from "../../lib/accountChoice";
import { AccountPicker } from "./AccountPicker";

const groupsFor = (cap: keyof Caps) => groupAccounts(initialTools(), initialAccounts(), cap);

function Harness({ groups, onPick }: { groups: AccountGroup[]; onPick: (r: AccountRef) => void }) {
  const [value, setValue] = useState<AccountRef | null>(groups[0]?.options[0]?.ref ?? null);
  return <AccountPicker groups={groups} value={value} onChange={(r) => { setValue(r); onPick(r); }} />;
}

describe("AccountPicker: una cuenta de cualquier herramienta", () => {
  it("agrupa por herramienta (icono, nombre y «experimental») y devuelve herramienta y cuenta a la vez", async () => {
    const user = userEvent.setup();
    const onPick = vi.fn();
    render(<Harness groups={groupsFor("export")} onPick={onPick} />);
    const picker = screen.getByRole("combobox", { name: "Cuenta" });
    expect(picker).toHaveTextContent("claude · mael@example.com (principal)");
    expect(picker).toHaveTextContent("· Claude Code");
    await user.click(picker);
    const listbox = await screen.findByRole("listbox");
    const groups = within(listbox).getAllByRole("group");
    expect(groups.map((g) => within(g).getAllByRole("option").length)).toEqual([3, 2, 2]);
    expect(within(groups[2]!).getByText("experimental")).toBeInTheDocument();
    expect(groups[2]!.querySelector("[data-tool-tone=agy]")).toHaveTextContent("AG");
    // Cada cuenta por su comando: el mismo correo en dos cuentas (o en dos herramientas) son opciones distintas.
    expect(within(listbox).getByRole("option", { name: "claude · mael@example.com (principal), Claude Code" })).toBeInTheDocument();
    expect(within(listbox).getByRole("option", { name: "claude-clientes · mael@example.com, Claude Code" })).toBeInTheDocument();
    expect(within(listbox).getByRole("option", { name: "claude-trabajo · mael@empresa.example, Claude Code" })).toBeInTheDocument();
    expect(within(listbox).getByText("claude-clientes", { selector: "code" })).toBeInTheDocument();
    await user.click(within(listbox).getByRole("option", { name: "codex-trabajo · mael@empresa.example, Codex" }));
    expect(onPick).toHaveBeenCalledWith({ tool: "codex", account: "trabajo" });
    expect(screen.getByRole("combobox", { name: "Cuenta" })).toHaveTextContent("codex-trabajo · mael@empresa.example· Codex");
  });

  it("con una sola herramienta se ve igual, sin grupos ni nombre de herramienta", async () => {
    const user = userEvent.setup();
    const claude = groupsFor("export").filter((g) => g.tool.id === "claude");
    render(<Harness groups={claude} onPick={() => {}} />);
    const picker = screen.getByRole("combobox", { name: "Cuenta" });
    expect(picker).not.toHaveTextContent("Claude Code");
    await user.click(picker);
    const listbox = await screen.findByRole("listbox");
    expect(within(listbox).queryByRole("group")).toBeNull();
    expect(within(listbox).getByRole("option", { name: "claude-trabajo · mael@empresa.example" })).toBeInTheDocument();
  });

  it("con una sola cuenta posible solo la muestra (no hay nada que elegir)", () => {
    const tools = initialTools().filter((t) => t.id === "codex");
    const groups = groupAccounts(tools, initialAccounts().filter((a) => a.name === "principal"), "auth");
    render(<Harness groups={groups} onPick={() => {}} />);
    expect(screen.queryByRole("combobox")).toBeNull();
    const only = screen.getByRole("group", { name: "Cuenta" });
    expect(only).toHaveTextContent("codex · mael@example.com (principal)");
    expect(only).toHaveTextContent("Sesión iniciada");
  });

  it("sin cuentas que elegir no pinta nada", () => {
    const { container } = render(<AccountPicker groups={[]} value={null} onChange={() => {}} />);
    expect(container).toBeEmptyDOMElement();
  });
});
