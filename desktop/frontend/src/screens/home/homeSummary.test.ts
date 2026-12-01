import { initialAccounts } from "../../bridge/mock/data";
import type { Server } from "../../bridge/serverTypes";
import type { SetupItem } from "../../bridge/setupTypes";
import type { Check } from "../../bridge/types";
import { attention, type AttentionInput } from "./homeSummary";

const item = (needed: boolean, blocked = ""): SetupItem => ({ id: "x", title: "Activar los comandos", detail: "", needed, needsAdmin: false, blocked });
const warn = (title: string) => ({ level: "warn", title }) as Check;
const none: AttentionInput = { setup: [], accounts: [], checks: [], server: { server: undefined, checks: undefined, error: undefined } };
const vps = { name: "vps" } as Server;

describe("Inicio: lo que pide atención", () => {
  it("nada, o aún no se sabe: no sale nada", () => {
    expect(attention(none)).toEqual([]);
    expect(attention({ ...none, setup: undefined, accounts: undefined, checks: undefined })).toEqual([]);
    expect(attention({ ...none, setup: [item(false), item(true, "política")] })).toEqual([]);
  });

  it("lo más importante primero, cada cosa con su pantalla", () => {
    const list = attention({ setup: [item(true)], accounts: initialAccounts(), checks: [warn("a"), warn("b"), warn("c"), warn("d")],
      server: { server: vps, checks: [warn("permisos abiertos")], error: undefined } });
    expect(list.map((a) => [a.id, a.title])).toEqual([
      ["setup", "Preparar este equipo: falta 1 paso"], ["server", "1 aviso en vps"], ["accounts", "2 cuentas sin sesión"], ["checks", "4 avisos en este equipo"]]);
    expect(list.map((a) => a.to)).toEqual([{ screen: "device" }, { screen: "server", tab: "status" }, { screen: "manage", tab: "accounts" }, { screen: "device" }]);
    expect(list[3]!.detail).toBe("a, b, c y 1 más");
  });

  it("un servidor que no responde es lo más serio", () => {
    expect(attention({ ...none, server: { server: vps, checks: undefined, error: "sin ruta" } })[0]).toMatchObject({ title: "vps no responde", detail: "sin ruta", tone: "danger" });
  });
});
