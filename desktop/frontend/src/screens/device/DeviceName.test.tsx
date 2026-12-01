import { screen, within } from "@testing-library/react";
import { renderWithBridge } from "../../test/render";
import { DeviceScreen } from "./DeviceScreen";

const card = () => screen.findByRole("region", { name: "Nombre de este equipo" });

describe("Este equipo → nombre", () => {
  it("dice el nombre fijo y los de antes", async () => {
    renderWithBridge(<DeviceScreen onNavigate={() => {}} />);
    expect(await within(await card()).findByText("fedora-pc")).toBeInTheDocument();
    expect(await card()).toHaveTextContent("También es tuyo lo que pone fedora: sus nombres de antes.");
  });

  it("se cambia sin más preguntas y el de antes queda como alias", async () => {
    const { user, bridge } = renderWithBridge(<DeviceScreen onNavigate={() => {}} />);
    const rename = vi.spyOn(bridge, "StartDeviceRename");
    await user.click(await screen.findByRole("button", { name: "Cambiar el nombre…" }));
    const dialog = screen.getByRole("dialog", { name: "Cambiar el nombre de este equipo" });
    const submit = within(dialog).getByRole("button", { name: "Cambiar el nombre" });
    expect(submit).toBeDisabled();
    await user.clear(within(dialog).getByLabelText("Nombre"));
    await user.type(within(dialog).getByLabelText("Nombre"), " portátil ");
    await user.click(submit);
    expect(rename).toHaveBeenCalledWith("portátil");
    expect(await screen.findByText(/pasa a llamarse «portátil»/)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Cerrar" }));
    expect(await within(await card()).findByText("portátil")).toBeInTheDocument();
    expect(await card()).toHaveTextContent("fedora o fedora-pc");
  });

  it("un nombre que no vale lo dice el backend y no cambia nada", async () => {
    const { user } = renderWithBridge(<DeviceScreen onNavigate={() => {}} />);
    await user.click(await screen.findByRole("button", { name: "Cambiar el nombre…" }));
    await user.clear(screen.getByLabelText("Nombre"));
    await user.type(screen.getByLabelText("Nombre"), "mal/nombre{Enter}");
    expect(await screen.findByText(/nombre de equipo no válido/)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Cerrar" }));
    expect(await within(await card()).findByText("fedora-pc")).toBeInTheDocument();
  });
});
