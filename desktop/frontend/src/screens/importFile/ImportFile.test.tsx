import { fireEvent, screen, within } from "@testing-library/react";
import { App } from "../../App";
import { renderWithBridge } from "../../test/render";

const DIR = "/home/mael/Descargas";
const drop = (name: string) => fireEvent.drop(screen.getAllByTestId("dropzone")[0]!, { dataTransfer: { files: [new File(["x"], name)] } });

describe("Traer cualquier archivo", () => {
  it("Inicio: un paquete de conversaciones abre Traer → De un archivo con el archivo y su resumen", async () => {
    const { bridge } = renderWithBridge(<App />);
    const detect = vi.spyOn(bridge, "DetectFile");
    expect(await screen.findByRole("region", { name: "Traer un archivo" })).toHaveTextContent("Suelta aquí cualquier archivo de copysse");
    drop("conversaciones-api-20261114-1310.copysse");
    expect(await screen.findByRole("heading", { level: 1, name: "Traer" })).toBeInTheDocument();
    expect(await screen.findByRole("tab", { name: "De un archivo" })).toHaveAttribute("aria-selected", "true");
    expect(detect).toHaveBeenCalledWith(`${DIR}/conversaciones-api-20261114-1310.copysse`);
    expect(await screen.findByRole("region", { name: "Contenido del archivo" })).toHaveTextContent(/2 conversaciones/);
    expect(screen.getByText("conversaciones-api-20261114-1310.copysse")).toBeInTheDocument();
  });

  it("Inicio: un archivo de cuenta lo abre con la frase de paso lista", async () => {
    const { bridge, user } = renderWithBridge(<App />);
    const imp = vi.spyOn(bridge, "StartAuthImport");
    await screen.findByRole("region", { name: "Traer un archivo" });
    drop("cuenta-claude-personal-20261114-1310.copysse-auth");
    await user.type(await screen.findByLabelText("Frase de paso"), "frase de paso larga");
    await user.click(screen.getByRole("button", { name: "Instalar mi cuenta" }));
    expect(imp).toHaveBeenCalledWith(`${DIR}/cuenta-claude-personal-20261114-1310.copysse-auth`, "", "", "frase de paso larga");
  });

  it("Inicio: un archivo de skills abre Traer con sus apartados", async () => {
    renderWithBridge(<App />);
    await screen.findByRole("region", { name: "Traer un archivo" });
    drop("extensiones-claude-20261130-1000.copysse");
    expect(await screen.findByRole("button", { name: "Instalar skills" })).toBeInTheDocument();
    expect(screen.getByText("Skills", { selector: "[role=status]" })).toBeInTheDocument();
  });

  it("un archivo que no es de copysse se explica en lenguaje llano y no navega", async () => {
    renderWithBridge(<App />);
    await screen.findByRole("region", { name: "Traer un archivo" });
    drop("vacaciones.zip");
    const alert = await screen.findByText(/Este archivo no es de copysse/);
    expect(alert.closest("[role=alert]")).toHaveTextContent(/«vacaciones.zip» no es un paquete.*Qué hacer/);
    expect(screen.getByRole("heading", { level: 1, name: "Inicio" })).toBeInTheDocument();
  });

  it("Traer → De un archivo: elegirlo muestra su formulario en la misma pantalla", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(within(screen.getByRole("navigation", { name: "Secciones" })).getByRole("button", { name: "Traer" }));
    await user.click(await screen.findByRole("tab", { name: "De un archivo" }));
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    expect(await screen.findByRole("region", { name: "Contenido del archivo" })).toBeInTheDocument();
    expect(screen.queryByRole("status", { name: "Otro tipo de archivo" })).toBeNull();
  });
});
