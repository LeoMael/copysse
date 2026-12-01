import { render, screen } from "@testing-library/react";
import type { OpConfirmDetails } from "../../bridge/opTypes";
import { ConfirmDetails } from "./ConfirmDetails";

const draw = (kind: string, details: OpConfirmDetails) =>
  render(<ConfirmDetails question={{ confirmId: "c1", kind, question: { kind: "danger", text: "¿Seguir?" }, danger: true, ...details }} />);

const DELIVERY = { id: "dn-1", from: "mael@otro", createdAt: "2026-12-01T10:00:00Z", server: "vps", tool: "claude", account: "personal", mode: "token" as const, expiresAt: "2026-12-02T10:00:00Z", keep: true };
const STOP = { handoff: "", from: "", here: false, tool: "codex", title: "", pid: 3377, started: "2026-11-30T10:00:00Z", cwd: "/home/copysse/scripts" };

describe("detalles de las confirmaciones de peligro", () => {
  it("trash_empty: qué se borra para siempre y cuánto se libera", () => {
    draw("trash_empty", { trash: { titles: ["Refactor <b>x</b>", ""], size: 830_000 } });
    const group = screen.getByRole("group", { name: "Qué se borra para siempre" });
    expect(group).toHaveTextContent("«Refactor <b>x</b>»");
    expect(group).toHaveTextContent("(sin título)");
    expect(group).toHaveTextContent("830 KB");
    expect(group.querySelector("b")).toBeNull();
  });

  it("runs_code: qué ejecuta cada una, como texto", () => {
    draw("runs_code", { code: [{ key: "skill:desplegar", detail: "scripts/deploy.sh <img src=x>" }] });
    const group = screen.getByRole("group", { name: "Qué ejecuta" });
    expect(group).toHaveTextContent("scripts/deploy.sh <img src=x>");
    expect(group.querySelector("img")).toBeNull();
  });

  it("with_secrets: los nombres, nunca los valores", () => {
    draw("with_secrets", { secrets: ["DEPLOY_TOKEN"] });
    expect(screen.getByRole("group", { name: "Secretos que viajan" })).toHaveTextContent("DEPLOY_TOKEN");
  });

  it("server_stop: un proceso suelto o un traspaso de otro equipo", () => {
    const { unmount } = draw("server_stop", { stop: STOP });
    const group = screen.getByRole("group", { name: "Qué se para" });
    expect(group).toHaveTextContent("3377");
    expect(group).toHaveTextContent("/home/copysse/scripts");
    expect(group).not.toHaveTextContent("Lo pasó");
    unmount();
    draw("server_stop", { stop: { ...STOP, handoff: "h-1", from: "mael@portatil", pid: 0 } });
    expect(screen.getByRole("group", { name: "Qué se para" })).toHaveTextContent("mael@portatil");
  });

  it("no_delivery_passphrase y keep_no_passphrase: lo que se pierde y lo que sigue igual", () => {
    for (const kind of ["no_delivery_passphrase", "keep_no_passphrase"]) {
      const { unmount } = draw(kind, { delivery: DELIVERY });
      const group = screen.getByRole("group", { name: "Sin frase de entrega" });
      expect(group).toHaveTextContent("las veces que quiera");
      expect(group).toHaveTextContent("el servidor solo no puede abrirla");
      expect(group).not.toHaveTextContent("una sola vez");
      unmount();
    }
  });

  it("unverified_delivery: quién dice que la dejó, cuándo y que no se puede comprobar", () => {
    draw("unverified_delivery", { delivery: DELIVERY });
    const group = screen.getByRole("group", { name: "Entrega sin comprobar" });
    expect(group).toHaveTextContent(/Dice que la dejó\s*mael desde otro/);
    expect(group).toHaveTextContent(/Dice que se subió/);
    expect(group).toHaveTextContent(/dn-1.*No se puede comprobar.*OTRA cuenta/);
  });

  it("server_ext_rm usa lo mismo que borrar conversaciones del servidor", () => {
    draw("server_ext_rm", { remove: { titles: ["traducir"], onlyCopy: ["traducir"], newer: [], freed: 1_900 } });
    expect(screen.getByRole("alert")).toHaveTextContent("Puede ser la única copia");
  });

  it("sin detalles, o con un kind que no los tiene, no enseña nada", () => {
    for (const kind of ["trash_empty", "runs_code", "server_stop", "no_delivery_passphrase", "unverified_delivery", "session_rm"]) {
      const { container, unmount } = draw(kind, kind === "session_rm" ? { trash: { titles: ["x"], size: 1 } } : {});
      expect(container).toBeEmptyDOMElement();
      unmount();
    }
  });
});
