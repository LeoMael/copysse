import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { Button } from "./button";
import { Dialog, DialogContent, DialogFooter } from "./dialog";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "./dropdown-menu";

/** Un diálogo como los de la app: se abre con estado, sin disparador de Radix. */
function Opener({ always }: { always?: boolean }) {
  const [open, setOpen] = useState(false);
  const close = () => setOpen(false);
  const dialog = (
    <Dialog open={open}>
      <DialogContent title="Hola" onEscape={close} closable>
        <DialogFooter><Button autoFocus data-autofocus onClick={close}>Hecho</Button></DialogFooter>
      </DialogContent>
    </Dialog>
  );
  return (
    <>
      <Button>otro</Button>
      <Button onClick={() => setOpen(true)}>Abrir</Button>
      <DropdownMenu>
        <DropdownMenuTrigger asChild><Button>Menú</Button></DropdownMenuTrigger>
        <DropdownMenuContent><DropdownMenuItem onSelect={() => setOpen(true)}>Desde el menú</DropdownMenuItem></DropdownMenuContent>
      </DropdownMenu>
      {(always || open) && dialog}
    </>
  );
}

describe("foco al cerrar un diálogo sin disparador", () => {
  it.each([true, false])("vuelve a quien lo abrió, cada vez (siempre montado: %s)", async (always) => {
    const user = userEvent.setup();
    render(<Opener always={always} />);
    const open = screen.getByRole("button", { name: "Abrir" });
    for (const how of ["Hecho", "Cerrar"]) {
      await user.click(open);
      expect(await screen.findByRole("button", { name: "Hecho" })).toHaveFocus();
      await user.click(screen.getByRole("button", { name: how }));
      await waitFor(() => expect(open).toHaveFocus());
    }
  });

  it("si lo abrió una opción de un menú, vuelve al botón del menú", async () => {
    const user = userEvent.setup();
    render(<Opener />);
    const menu = screen.getByRole("button", { name: "Menú" });
    await user.click(menu);
    await user.click(await screen.findByRole("menuitem", { name: "Desde el menú" }));
    await screen.findByRole("button", { name: "Hecho" });
    await user.keyboard("{Escape}");
    await waitFor(() => expect(menu).toHaveFocus());
  });
});
