import { initialAccounts, initialTools } from "../bridge/mock/data";
import { groupAccounts, parseRefKey, refKey, resolveChoice } from "./accountChoice";

const tools = initialTools();
const accounts = initialAccounts();

describe("elegir una cuenta (y con ella la herramienta)", () => {
  it("agrupa por herramienta: solo las detectadas con la capacidad, la principal primero", () => {
    const groups = groupAccounts(tools, accounts, "export");
    expect(groups.map((g) => g.tool.id)).toEqual(["claude", "codex", "agy"]);
    expect(groups[2]!.options.map((o) => o.label)).toEqual(["agy · cuenta principal", "agy2 · cuenta 2"]);
    expect(groups[0]!.options[0]).toMatchObject({ ref: { tool: "claude", account: "personal" }, label: "claude · mael@example.com (principal)", hint: "Sesión iniciada" });
    expect(groupAccounts(tools, accounts, "auth").map((g) => g.tool.id)).toEqual(["claude", "codex"]);
  });

  it("una herramienta sin cuentas enumeradas ofrece su principal (\"\")", () => {
    const groups = groupAccounts(tools, accounts.filter((a) => a.tool !== "codex"), "auth");
    expect(groups[1]!.options).toEqual([{ ref: { tool: "codex", account: "" }, label: "Cuenta principal", hint: "" }]);
  });

  it("por defecto: la pedida; si no existe, la principal de su herramienta; si no, la de la primera", () => {
    const groups = groupAccounts(tools, accounts, "auth");
    expect(resolveChoice(groups, { tool: "codex", account: "trabajo" })).toEqual({ tool: "codex", account: "trabajo" });
    expect(resolveChoice(groups, { tool: "codex", account: "no-existe" })).toEqual({ tool: "codex", account: "principal" });
    expect(resolveChoice(groups, { tool: "agy" })).toEqual({ tool: "claude", account: "personal" });
    expect(resolveChoice(groups)).toEqual({ tool: "claude", account: "personal" });
    expect(resolveChoice([], { tool: "claude" })).toBeNull();
  });

  it("la elección viaja como texto en el desplegable y vuelve igual", () => {
    for (const ref of [{ tool: "claude", account: "trabajo" }, { tool: "codex", account: "" }]) expect(parseRefKey(refKey(ref))).toEqual(ref);
  });
});
