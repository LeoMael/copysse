import { render, screen } from "@testing-library/react";
import { LineList } from "./LineList";

describe("LineList", () => {
  it("pinta el texto como texto, nunca como HTML", () => {
    const evil = '<img src=x onerror="alert(1)">';
    const { container } = render(<LineList lines={[{ kind: "danger", text: evil }]} />);
    expect(screen.getByText(evil)).toBeInTheDocument();
    expect(container.querySelector("img")).toBeNull();
    expect(container.innerHTML).toContain("&lt;img");
  });

  it("el nivel va en el icono (para lectores de pantalla), nunca como palabra visible", () => {
    const { container } = render(<LineList lines={[{ kind: "ok", text: "bien" }, { kind: "warn", text: "ojo" }]} />);
    expect(screen.getByRole("img", { name: "Correcto" })).toBeInTheDocument();
    expect(screen.getByRole("img", { name: "Aviso" })).toBeInTheDocument();
    expect(container.textContent).toBe("bienojo");
  });

  it("no pinta nada sin líneas", () => {
    const { container } = render(<LineList lines={[]} />);
    expect(container).toBeEmptyDOMElement();
  });
});
