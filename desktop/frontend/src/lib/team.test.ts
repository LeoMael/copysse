import type { TeamEntry } from "../bridge/teamTypes";
import { destinations, pickDestination } from "./destinations";
import { teamServerName, teamStatus, validMemberLabel, validMemberName, validTeamName } from "./team";

const entry = (team: string, joined: boolean, consent: boolean): TeamEntry =>
  ({ team, server: `vps-${team}`, target: `copysse-${team}@vps`, joined, members: [], chats: 0, consent });
const vps = { name: "vps", target: "copysse@vps", hubDir: "~/.copysse-hub", default: true, spaces: ["personal"], team: "" };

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

  it("los destinos son tu espacio y los grupos a los que te uniste; por omisión, el grupo con el que se llega", () => {
    const list = destinations(vps, [entry("acme", true, false), entry("diseno", false, false)]);
    expect(list.map((d) => d.label)).toEqual(["Mi espacio", "Grupo acme"]);
    expect(list[1]).toEqual({ key: "team:acme", label: "Grupo acme", server: "vps-acme", team: "acme", consent: false });
    expect(pickDestination(list, null, undefined)?.key).toBe("personal");
    expect(pickDestination(list, null, "acme")?.key).toBe("team:acme");
    expect(pickDestination(list, "personal", "acme")?.key).toBe("personal");
    expect(destinations(undefined, undefined)).toEqual([]);
  });
});
