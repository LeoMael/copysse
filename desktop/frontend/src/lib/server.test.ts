import { asksPassword, hostOf, serverStatus, suggestedName, validName, validTarget } from "./server";
import type { Check } from "../bridge/types";

const check = (level: Check["level"]): Check => ({ id: level, tool: "", account: "", level, title: "", detail: "", fixId: "", fixLabel: "" });
const vps = { name: "vps", target: "copysse@vps.example.com", port: 0, identity: "", hubDir: "~/.copysse-hub", default: true, lastUsed: false, connection: "unknown" as const, spaces: ["personal"], team: "" };

describe("servidor propio", () => {
  it("valida usuario@equipo y saca el equipo", () => {
    expect(validTarget(" root@vps.example.com ")).toBe(true);
    expect(validTarget("vps.example.com")).toBe(false);
    expect(validTarget("root @vps")).toBe(false);
    expect(hostOf("root@vps.example.com")).toBe("vps.example.com");
    expect(hostOf("vps")).toBe("");
  });

  it("propone el nombre como el backend", () => {
    expect(suggestedName("VPS.example.com")).toBe("vps");
    expect(suggestedName("mi_casa.lan")).toBe("mi-casa");
    expect(suggestedName("[2001:db8::1]")).toBe("2001-db8--1");
    expect(suggestedName("")).toBe("servidor");
  });

  it("valida nombres y reconoce que falta la contraseña", () => {
    expect(validName(" mi-vps2 ")).toBe(true);
    expect(["", "Vps", "-vps", "mi vps", "a".repeat(33)].some(validName)).toBe(false);
    expect(asksPassword("no se pudo conectar con vps: el servidor pide la contraseña")).toBe(true);
    expect(asksPassword("no se pudo conectar con vps")).toBe(false);
    expect(asksPassword(undefined)).toBe(false);
  });

  it("resume el estado para Inicio", () => {
    expect(serverStatus(undefined, undefined, undefined)).toBeUndefined();
    expect(serverStatus([], undefined, undefined)).toEqual({ label: "Sin conectar", tone: "muted" });
    expect(serverStatus([vps], undefined, "no se pudo conectar")).toEqual({ label: "Sin conexión", tone: "danger" });
    expect(serverStatus([vps], undefined, undefined)).toBeUndefined();
    expect(serverStatus([vps], [check("ok"), check("warn")], undefined)).toEqual({ label: "1 aviso", tone: "warn" });
    expect(serverStatus([vps], [check("ok")], undefined)).toEqual({ label: "Todo bien", tone: "ok" });
  });
});
