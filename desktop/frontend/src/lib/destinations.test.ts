import type { TeamEntry } from "../bridge/teamTypes";
import { destinations, destMissing, destText, knownSpaces, pickDestination } from "./destinations";

const entry = (team: string, joined: boolean, consent: boolean): TeamEntry =>
  ({ team, server: `vps-${team}`, target: `copysse-${team}@vps`, joined, members: [], chats: 0, consent });
const vps = { name: "vps", target: "copysse@vps", port: 0, identity: "", hubDir: "~/.copysse-hub", default: false, lastUsed: true, connection: "connected" as const, spaces: ["personal"], team: "" };
const space = (name: string, over = {}) => ({ name, encrypted: true, open: true, downgraded: false, ...over });
const SPACES = [space("personal"), space("notas", { encrypted: false }), space("trabajo", { open: false }), space("raro", { encrypted: false, downgraded: true })];
const list = destinations({ server: vps, spaces: SPACES, teams: [entry("acme", true, false), entry("diseno", false, false)], loose: true });
const by = (key: string) => list.find((d) => d.key === key);

describe("dónde dentro del servidor", () => {
  it("tus workspaces, lo suelto y los grupos a los que te uniste", () => {
    expect(list.map((d) => d.label)).toEqual(["personal", "notas", "trabajo", "raro", "Suelto", "Grupo acme"]);
    expect(by("space:notas")).toMatchObject({ server: "vps", space: "notas", team: "", plain: true, locked: false });
    expect(by("team:acme")).toMatchObject({ server: "vps-acme", space: "", team: "acme", consent: false });
    expect(destinations({ server: undefined, spaces: SPACES, teams: undefined, loose: true })).toEqual([]);
  });

  it("por omisión, con lo que se llegó; si no, el último usado; lo elegido manda", () => {
    expect(pickDestination(list, null, {})?.key).toBe("space:personal");
    expect(pickDestination(list, null, { last: "notas" })?.key).toBe("space:notas");
    expect(pickDestination(list, null, { space: "trabajo", last: "notas" })?.key).toBe("space:trabajo");
    expect(pickDestination(list, null, { team: "acme", last: "notas" })?.key).toBe("team:acme");
    expect(pickDestination(list, "loose", { team: "acme" })?.key).toBe("loose");
    expect(pickDestination([], null, { last: "notas" })).toBeUndefined();
  });

  it("dice por qué aún no se puede usar", () => {
    expect(destMissing(by("space:personal"))).toBe("");
    expect(destMissing(by("space:trabajo"))).toMatch(/Abre antes «trabajo»/);
    expect(destMissing(by("space:raro"))).toMatch(/no se puede usar/);
    expect(destMissing(by("team:acme"))).toMatch(/consentimiento/);
    expect(destMissing(undefined)).not.toBe("");
  });

  it("lo nombra en una frase, y sin conexión ofrece los que ya se abrieron aquí", () => {
    expect([by("space:notas"), by("loose"), by("team:acme")].map((d) => destText(d!))).toEqual(["vps · notas", "vps · suelto", "el grupo acme"]);
    expect(knownSpaces(vps)).toEqual([{ name: "personal", encrypted: true, open: true, downgraded: false }]);
  });
});
