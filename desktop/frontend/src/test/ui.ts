import { screen, within } from "@testing-library/react";
import type userEvent from "@testing-library/user-event";

type User = ReturnType<typeof userEvent.setup>;

/** Elige una opción de un desplegable de Radix (combobox → listbox → option). */
export async function selectOption(user: User, combobox: string | RegExp, option: string | RegExp) {
  await user.click(await screen.findByRole("combobox", { name: combobox }));
  const listbox = await screen.findByRole("listbox");
  await user.click(within(listbox).getByRole("option", { name: option }));
}

/** Abre el menú «…» de una tarjeta y elige una acción. */
export async function menuAction(user: User, trigger: string | RegExp, item: string | RegExp) {
  await user.click(await screen.findByRole("button", { name: trigger }));
  await user.click(await screen.findByRole("menuitem", { name: item }));
}

/**
 * Flecha en un grupo de radios de Radix: el foco se mueve en un setTimeout y solo marca la opción si la
 * tecla sigue pulsada (como en un navegador de verdad), así que se suelta después.
 */
export async function arrow(user: User, key: "ArrowUp" | "ArrowDown", times = 1) {
  for (let i = 0; i < times; i++) {
    await user.keyboard(`{${key}>}`);
    await new Promise((r) => setTimeout(r, 0));
    await user.keyboard(`{/${key}}`);
  }
}
