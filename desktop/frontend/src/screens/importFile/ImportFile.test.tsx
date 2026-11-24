import { fireEvent, screen, within } from "@testing-library/react";
import { App } from "../../App";
import { renderWithBridge } from "../../test/render";

const DIR = "/home/mael/Descargas";
const drop = (name: string) => fireEvent.drop(screen.getAllByTestId("dropzone")[0]!, { dataTransfer: { files: [new File(["x"], name)] } });

describe("Importar cualquier archivo", () => {
  it("Inicio: un paquete de conversaciones abre «Traer conversaciones» con el archivo y su resumen", async () => {
    const { bridge } = renderWithBridge(<App />);
    const detect = vi.spyOn(bridge, "DetectFile");
    const zone = await screen.findByRole("region", { name: "Importar archivo" });
    expect(zone).toHaveTextContent("Suelta aquí cualquier archivo de copysse");
    drop("conversaciones-api-20261114-1310.copysse");
    expect(await screen.findByRole("heading", { name: "Traer conversaciones a este equipo" })).toBeInTheDocument();
    expect(detect).toHaveBeenCalledWith(`${DIR}/conversaciones-api-20261114-1310.copysse`);
    expect(await screen.findByRole("region", { name: "Contenido del archivo" })).toHaveTextContent(/2 conversaciones/);
    expect(screen.getByText("conversaciones-api-20261114-1310.copysse")).toBeInTheDocument();
  });

  it("Inicio: un archivo de cuenta abre «Traer mi cuenta» con la frase de paso lista", async () => {
    const { bridge, user } = renderWithBridge(<App />);
    const imp = vi.spyOn(bridge, "StartAuthImport");
    await screen.findByRole("region", { name: "Importar archivo" });
    drop("cuenta-claude-personal-20261114-1310.copysse-auth");
    expect(await screen.findByRole("heading", { name: "Traer mi cuenta a este equipo" })).toBeInTheDocument();
    await user.type(await screen.findByLabelText("Frase de paso"), "frase de paso larga");
    await user.click(screen.getByRole("button", { name: "Instalar mi cuenta" }));
    expect(imp).toHaveBeenCalledWith(`${DIR}/cuenta-claude-personal-20261114-1310.copysse-auth`, "", "", "frase de paso larga");
  });

  it("un archivo que no es de copysse se explica en lenguaje llano y no navega", async () => {
    renderWithBridge(<App />);
    await screen.findByRole("region", { name: "Importar archivo" });
    drop("vacaciones.zip");
    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("Este archivo no es de copysse: no contiene conversaciones ni una cuenta.");
    expect(alert).toHaveTextContent("«vacaciones.zip» no es un paquete");
    expect(alert).toHaveTextContent(/Qué hacer/);
    expect(screen.getByRole("heading", { name: "¿Qué quieres hacer?" })).toBeInTheDocument();
  });

  it("«Importar archivo» de la barra lateral: elegir el archivo muestra su formulario en la misma pantalla", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(within(screen.getByRole("navigation")).getByRole("button", { name: "Importar archivo" }));
    expect(screen.getByRole("heading", { name: "Importar archivo" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    expect(await screen.findByRole("region", { name: "Contenido del archivo" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: "Importar archivo" })).toBeInTheDocument();
    expect(screen.queryByRole("status", { name: "Otro tipo de archivo" })).toBeNull();
  });
});
