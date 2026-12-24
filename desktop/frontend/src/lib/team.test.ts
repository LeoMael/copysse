import type { TeamEntry } from "../bridge/teamTypes";
import { teamServerName, teamStatus, validMemberLabel, validMemberName, validTeamName } from "./team";

const entry = (team: string, joined: boolean, consent: boolean): TeamEntry =>
  ({ team, server: `vps-${team}`, target: `copysse-${team}@vps`, joined, members: [], chats: 0, consent });

describe("grupos", () => {
  it("valida los nombres como el backend", () => {
    expect(validTeamName("acme")).toBe(true);
    expect(validTeamName("mi-grupo-2")).toBe(true);
    expect(validTeamName("personal")).toBe(false);
    expect(validTeamName("Acme")).toBe(false);
    expect(validTeamName("a".repeat(25))).toBe(false);
    expect(validMemberLabel("ana")).toBe(true);
    expect(validMemberLabel("-ana")).toBe(false);
    expect(validMemberName("")).toBe(true);
    expect(validMemberName("Mael G.")).toBe(true);
    expect(validMemberName(" Mael")).toBe(false);
    expect(validMemberName("ana/portátil")).toBe(false);
  });

  it("nombra el servidor del grupo como teamServerName", () => {
    expect(teamServerName("vps.example.com", "acme")).toBe("vps-acme");
    expect(teamServerName("mi_casa.lan", "web")).toBe("mi-casa-web");
    expect(teamServerName(`${"x".repeat(40)}.lan`, "acme")).toBe(`${"x".repeat(27)}-acme`);
  });

  it("dice su estado en pocas palabras", () => {
    expect(teamStatus(entry("a", false, false))).toEqual({ label: "Aún no te has unido", tone: "muted" });
    expect(teamStatus(entry("a", true, false))).toEqual({ label: "Falta tu consentimiento", tone: "warn" });
    expect(teamStatus({ ...entry("a", true, true), error: "el servidor no responde" })).toEqual({ label: "No se pudo leer", tone: "warn" });
    expect(teamStatus(entry("a", true, true))).toEqual({ label: "Compartiendo", tone: "ok" });
  });
});
