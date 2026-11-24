import { act, screen, waitFor, within } from "@testing-library/react";
import { App } from "../../App";
import { createMockBridge } from "../../bridge/mock";
import { renderWithBridge } from "../../test/render";
import { AccountsScreen } from "../accounts/AccountsScreen";
import { SetupNotice } from "./SetupNotice";
import { SetupScreen } from "./SetupScreen";

describe("Preparar este equipo", () => {
  it("lista todo con su explicación: lo necesario marcado, lo bloqueado aparte y con el porqué plegado; una sola confirmación", async () => {
    const { user, bridge } = renderWithBridge(<SetupScreen tool="" onNavigate={() => {}} />);
    const start = vi.spyOn(bridge, "StartSetup");
    const shell = await screen.findByRole("checkbox", { name: "Activar los comandos de las cuentas en la terminal" });
    expect(shell).toBeChecked();
    expect(screen.getByText(/Añade una línea a ~\/\.bashrc/)).toBeInTheDocument();
    expect(screen.getByRole("checkbox", { name: "Guardar las llaves en el llavero del sistema" })).not.toBeChecked();
    expect(within(screen.getByRole("region", { name: "Hace falta" })).getAllByRole("checkbox")).toEqual([shell]);
    const blocked = screen.getByRole("region", { name: "No se puede hacer desde aquí" });
    expect(blocked).toHaveTextContent("Permitir los comandos de copysse en PowerShell");
    expect(within(blocked).queryByRole("checkbox")).toBeNull();
    const why = within(blocked).getByRole("button", { name: "Por qué no se puede" });
    expect(why).toHaveAttribute("aria-expanded", "false");
    await user.click(why);
    expect(within(blocked).getByText(/^Tu empresa lo impide con una política/)).toBeVisible();
    expect(screen.getByText("Nada de esto necesita permisos de administrador.")).toBeInTheDocument();

    await user.click(screen.getByRole("checkbox", { name: "Guardar las llaves en el llavero del sistema" }));
    await user.click(screen.getByRole("button", { name: "Preparar" }));
    expect(start).toHaveBeenCalledExactlyOnceWith(["shell-functions", "keyring"]);
    const dialog = await screen.findByRole("dialog", { name: "Preparar este equipo" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    expect(await within(dialog).findByText("Hecho: Activar los comandos de las cuentas en la terminal")).toBeInTheDocument();
    await user.click(within(dialog).getByRole("button", { name: "Cerrar" }));
    // Queda lo bloqueado: no es "listo", pero lo que se puede hacer desde aquí ya está.
    expect(await screen.findByText("Ya está hecho todo lo que se puede hacer desde aquí.")).toBeInTheDocument();
    expect(screen.queryByText("Este equipo ya está listo")).toBeNull();
  });

  it("si no falta nada: «Este equipo ya está listo», lo que ya está y solo «Ir a Inicio» (sin lista ni «Preparar»)", async () => {
    const go = vi.fn();
    renderWithBridge(<SetupScreen tool="" onNavigate={go} />, createMockBridge({ delayMs: 0, setupReady: true }));
    expect(await screen.findByText("Este equipo ya está listo")).toBeInTheDocument();
    expect(screen.getByText("Activar los comandos de las cuentas en la terminal")).toBeInTheDocument();
    expect(screen.queryByRole("checkbox")).toBeNull();
    expect(screen.queryByRole("button", { name: /Preparar/ })).toBeNull();
    expect(screen.queryByRole("button", { name: "Ahora no" })).toBeNull();
    screen.getByRole("button", { name: "Ir a Inicio" }).click();
    expect(go).toHaveBeenCalledWith({ screen: "home" });
  });

  it("si no falta nada: no se abre sola, Inicio dice «Listo» y las pantallas no avisan", async () => {
    const r = renderWithBridge(<App />, createMockBridge({ delayMs: 0, firstRun: true, setupReady: true }));
    expect(await screen.findByRole("heading", { name: "¿Qué quieres hacer?" })).toBeInTheDocument();
    expect(await screen.findByRole("button", { name: /^Preparar este equipo.*Listo$/ })).toBeInTheDocument();
    expect(screen.queryByText(/^Faltan? \d/)).toBeNull();
    r.unmount();

    const ready = createMockBridge({ delayMs: 0, setupReady: true });
    const plan = vi.spyOn(ready, "SetupPlan");
    renderWithBridge(<SetupNotice />, ready);
    await waitFor(() => expect(plan).toHaveBeenCalled());
    await act(async () => { await plan.mock.results[0]?.value; });
    expect(screen.queryByRole("region", { name: "Preparar este equipo" })).toBeNull();
  });

  it("se abre solo la primera vez (FirstRun) y se llega desde Inicio y Diagnóstico", async () => {
    const { unmount } = renderWithBridge(<App />, createMockBridge({ delayMs: 0, firstRun: true }));
    expect(await screen.findByRole("heading", { name: "Preparar este equipo" })).toBeInTheDocument();
    unmount();

    const r = renderWithBridge(<App />);
    await r.user.click(await screen.findByRole("button", { name: /Preparar este equipo.*Falta 1 paso/ }));
    expect(await screen.findByRole("heading", { name: "Preparar este equipo" })).toBeInTheDocument();
    await r.user.click(within(screen.getByRole("navigation")).getByRole("button", { name: "Diagnóstico" }));
    await r.user.click(await within(screen.getByRole("main")).findByRole("button", { name: "Preparar este equipo" }));
    expect(await screen.findByRole("heading", { name: "Preparar este equipo" })).toBeInTheDocument();
  });

  it("sin FirstRun, la app empieza en Inicio", async () => {
    renderWithBridge(<App />);
    await waitFor(() => expect(screen.getByRole("heading", { name: "¿Qué quieres hacer?" })).toBeInTheDocument());
  });

  it("las pantallas avisan al principio si hay que preparar el equipo y lo hacen con un botón (p. ej., Añadir cuentas)", async () => {
    const { user, bridge } = renderWithBridge(<AccountsScreen tool="claude" onNavigate={() => {}} />);
    const start = vi.spyOn(bridge, "StartSetup");
    await user.click(await screen.findByRole("button", { name: "Añadir cuentas" }));
    const notice = await within(screen.getByRole("region", { name: "Añadir cuentas" })).findByRole("region", { name: "Preparar este equipo" });
    expect(notice).toHaveTextContent("Activar los comandos de las cuentas en la terminal");
    expect(notice).not.toHaveTextContent("PowerShell");
    await user.click(within(notice).getByRole("button", { name: "Preparar ahora" }));
    expect(start).toHaveBeenCalledWith(["shell-functions"]);
    const dialog = await screen.findByRole("dialog", { name: "Preparar este equipo" });
    await user.click(await within(dialog).findByRole("button", { name: "Sí" }));
    await user.click(await within(dialog).findByRole("button", { name: "Cerrar" }));
    await waitFor(() => expect(screen.queryByRole("region", { name: "Preparar este equipo" })).toBeNull());
  });
});
