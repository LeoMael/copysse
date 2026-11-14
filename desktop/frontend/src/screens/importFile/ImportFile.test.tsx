import { fireEvent, screen, within } from "@testing-library/react";
import { App } from "../../App";
import { renderWithBridge } from "../../test/render";
import { ReceiveChatsWizard } from "../receiveChats/ReceiveChatsWizard";

const DIR = "/home/mael/Descargas";
const drop = (name: string) =>
  fireEvent.drop(screen.getByTestId("dropzone"), { dataTransfer: { files: [new File(["x"], name)] } });

describe("Importar cualquier archivo", () => {
  it("Inicio: un paquete de conversaciones abre «Traer conversaciones» con el archivo y su resumen", async () => {
    const { bridge, user } = renderWithBridge(<App />);
    const detect = vi.spyOn(bridge, "DetectFile");
    const zone = await screen.findByRole("region", { name: "Importar archivo" });
    expect(zone).toHaveTextContent("Suelta aquí cualquier archivo de copysse");
    drop("conversaciones-api-20261114-1310.copysse");
    expect(await screen.findByRole("heading", { name: "Traer conversaciones a este equipo" })).toBeInTheDocument();
    expect(detect).toHaveBeenCalledWith(`${DIR}/conversaciones-api-20261114-1310.copysse`);
    expect(screen.getByRole("heading", { name: /Paso 2 de 6.*Resumen/ })).toBeInTheDocument();
    expect(await screen.findByRole("region", { name: "Contenido del archivo" })).toHaveTextContent(/2 conversaciones/);
    await user.click(screen.getByRole("button", { name: /Atrás/ }));
    expect(await screen.findByText("conversaciones-api-20261114-1310.copysse")).toBeInTheDocument();
  });

  it("Inicio: un archivo de cuenta abre «Traer mi cuenta» en la frase de paso", async () => {
    const { bridge, user } = renderWithBridge(<App />);
    const imp = vi.spyOn(bridge, "StartAuthImport");
    await screen.findByRole("region", { name: "Importar archivo" });
    drop("cuenta-claude-personal-20261114-1310.copysse-auth");
    expect(await screen.findByRole("heading", { name: "Traer mi cuenta a este equipo" })).toBeInTheDocument();
    expect(screen.getByRole("heading", { name: /Paso 2 de 4.*Frase de paso/ })).toBeInTheDocument();
    await user.type(screen.getByLabelText("Frase de paso"), "frase de paso larga");
    await user.click(screen.getByRole("button", { name: "Instalar en este equipo" }));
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

  it("la barra lateral tiene «Importar archivo» y elegir archivo enruta igual", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(within(screen.getByRole("navigation")).getByRole("button", { name: "Importar archivo" }));
    expect(screen.getByRole("heading", { name: "Importar archivo" })).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    expect(await screen.findByRole("heading", { name: "Traer conversaciones a este equipo" })).toBeInTheDocument();
  });

  it("«Traer conversaciones» con un archivo de cuenta redirige a «Traer mi cuenta»", async () => {
    const onNavigate = vi.fn();
    const { user } = renderWithBridge(<ReceiveChatsWizard tool="claude" onNavigate={onNavigate} />);
    drop("claude-personal-token-2026-11-12.copysse-auth");
    const card = await screen.findByRole("region", { name: "Otro tipo de archivo" });
    expect(card).toHaveTextContent("Este archivo contiene una cuenta, no conversaciones.");
    expect(screen.getByRole("button", { name: /Siguiente/ })).toBeDisabled();
    await user.click(within(card).getByRole("button", { name: "Abrir Traer mi cuenta" }));
    expect(onNavigate).toHaveBeenCalledWith({ screen: "receiveAccount", tool: "claude", path: `${DIR}/claude-personal-token-2026-11-12.copysse-auth` });
  });

  it("de punta a punta: el archivo equivocado en «Traer mi cuenta» lleva a «Traer conversaciones» con él", async () => {
    const { user } = renderWithBridge(<App />);
    await user.click(within(screen.getByRole("navigation")).getByRole("button", { name: "Traer mi cuenta" }));
    drop("conversaciones-web-20261114-1310.copysse");
    await user.click(await screen.findByRole("button", { name: "Abrir Traer conversaciones" }));
    expect(await screen.findByRole("heading", { name: /Paso 2 de 6.*Resumen/ })).toBeInTheDocument();
    expect(await screen.findByRole("region", { name: "Contenido del archivo" })).toBeInTheDocument();
  });
});
