import { render, screen } from "@testing-library/react";
import { AccountName } from "./AccountName";

describe("AccountName: cada cuenta por su comando", () => {
  it("el comando en monoespaciada y, al lado, el correo: dos con el mismo correo se distinguen", () => {
    render(<ul><li><AccountName account={{ command: "claude", email: "ana@x.es", name: "default" }} /></li>
      <li><AccountName account={{ command: "claude2", email: "ana@x.es", name: "2" }} /></li></ul>);
    const [a, b] = screen.getAllByRole("listitem");
    expect(a).toHaveTextContent("claude · ana@x.es");
    expect(b).toHaveTextContent("claude2 · ana@x.es");
    expect(screen.getByText("claude2", { selector: "code" })).toBeInTheDocument();
    expect(screen.getAllByText("ana@x.es")).toHaveLength(2);
  });

  it("sin correo, el comando y el nombre; de otro equipo, el nombre y el equipo", () => {
    render(<ul><li><AccountName account={{ command: "codex2", email: "", name: "2" }} /></li>
      <li><AccountName account={{ command: "", email: "", name: "2" }} device="vps" /></li></ul>);
    const [a, b] = screen.getAllByRole("listitem");
    expect(a).toHaveTextContent("codex2 · cuenta 2");
    expect(b).toHaveTextContent("cuenta 2 de vps");
    expect(b!.querySelector("code")).toBeNull();
  });
});
