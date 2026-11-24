import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useRef, useState } from "react";
import { renderWithBridge } from "../../test/render";
import { FileDrop } from "../FileDrop";
import { PassphrasePair } from "./PassphrasePair";
import { PathField } from "../PathField";
import { FlowSection } from "./FlowSection";
import type { PassphraseState } from "./passphrase";
import { StepIndicator } from "./StepIndicator";

function Toggle() {
  const [open, setOpen] = useState(false);
  return (
    <FlowSection n={2} title="Cómo" status="done" open={open} onToggle={() => setOpen((o) => !o)} summary="Lo recomendado" description="Qué se decide">
      <p>contenido</p>
    </FlowSection>
  );
}

describe("FlowSection: apartado numerado", () => {
  it("dice su número y su estado al lector de pantalla; uno pendiente solo enseña el título", () => {
    render(<FlowSection n={3} title="Destino" status="pending"><p>campos</p></FlowSection>);
    expect(screen.getByRole("region", { name: "Destino, paso 3, pendiente" })).toBeInTheDocument();
    expect(screen.queryByText("campos")).toBeNull();
  });

  it("plegable: resumen y «Cambiar»; abierto, la explicación, el contenido y «Hecho»", async () => {
    const user = userEvent.setup();
    render(<Toggle />);
    const region = screen.getByRole("region", { name: "Cómo, paso 2, hecho" });
    expect(region).toHaveTextContent("Lo recomendado");
    expect(screen.queryByText("contenido")).toBeNull();
    const button = within(region).getByRole("button", { name: "Cambiar (Cómo)" });
    expect(button).toHaveAttribute("aria-expanded", "false");
    await user.click(button);
    expect(screen.getByText("contenido")).toBeInTheDocument();
    expect(region).toHaveTextContent("Qué se decide");
    expect(region).not.toHaveTextContent("Lo recomendado");
    expect(within(region).getByRole("button", { name: "Hecho (Cómo)" })).toHaveAttribute("aria-expanded", "true");
  });
});

describe("StepIndicator", () => {
  it("«Paso 2 de 3» y el paso actual marcado", () => {
    render(<StepIndicator steps={["Uno", "Dos", "Tres"]} current={1} />);
    const nav = screen.getByRole("navigation", { name: "Pasos" });
    expect(nav).toHaveTextContent("Paso 2 de 3");
    expect(within(nav).getAllByRole("listitem").find((li) => li.getAttribute("aria-current") === "step")).toHaveTextContent("Dos");
  });
});

function Pair({ onChange }: { onChange: (s: PassphraseState) => void }) {
  const a = useRef<HTMLInputElement>(null);
  const b = useRef<HTMLInputElement>(null);
  return <PassphrasePair first={a} second={b} onChange={onChange} />;
}

describe("PassphrasePair", () => {
  it("medidor y coincidencia al vuelo: fuera de los campos solo sale la longitud y un sí/no", async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    render(<Pair onChange={onChange} />);
    await user.type(screen.getByLabelText("Frase de paso"), "doce letras!");
    expect(screen.getByRole("meter", { name: "Longitud de la frase de paso" })).toHaveAttribute("aria-valuenow", "12");
    expect(screen.getByText("Longitud suficiente.")).toBeInTheDocument();
    await user.type(screen.getByLabelText("Repite la frase de paso"), "doce letras");
    expect(screen.getByText("Aún no coinciden.")).toBeInTheDocument();
    await user.type(screen.getByLabelText("Repite la frase de paso"), "!");
    expect(screen.getByText("Coinciden.")).toBeInTheDocument();
    expect(onChange).toHaveBeenLastCalledWith({ length: 12, repeated: true, match: true });
    for (const [s] of onChange.mock.calls) expect(JSON.stringify(s)).not.toContain("doce");
  });
});

function DropHarness({ onPath }: { onPath: (p: string) => void }) {
  const [path, setPath] = useState("");
  const pick = (p: string) => { onPath(p); setPath(p); };
  return <FileDrop path={path} onPath={pick} pickTitle="Abrir" ext=".copysse" prompt="Suelta aquí" status={path ? { tone: "ok", label: "Conversaciones" } : undefined} />;
}

describe("FileDrop: zona y tarjeta del archivo (las mismas en las tres pantallas de traer)", () => {
  it("sin archivo, la zona con «Elegir archivo…»; con él, nombre, carpeta, qué es y «Elegir otro…»; acepta otro soltado", async () => {
    const onPath = vi.fn();
    const { user } = renderWithBridge(<DropHarness onPath={onPath} />);
    expect(screen.getByTestId("dropzone")).toHaveTextContent("Archivo .copysse");
    await user.click(screen.getByRole("button", { name: "Elegir archivo…" }));
    expect(onPath).toHaveBeenCalledWith("/home/mael/Descargas/sesiones-claude-2026-11-12.copysse");
    const card = await screen.findByRole("group", { name: "Archivo elegido" });
    expect(card).toHaveTextContent("sesiones-claude-2026-11-12.copysse");
    expect(card).toHaveTextContent("en /home/mael/Descargas");
    expect(within(card).getByRole("status")).toHaveTextContent("Conversaciones");
    expect(within(card).getByRole("button", { name: "Elegir otro…" })).toBeInTheDocument();
    fireEvent.drop(screen.getByTestId("dropzone"), { dataTransfer: { files: [new File(["x"], "otro.copysse")] } });
    expect(onPath).toHaveBeenLastCalledWith("/home/mael/Descargas/otro.copysse");
    expect(await screen.findByText("otro.copysse")).toBeInTheDocument();
  });
});

function PathHarness({ onChange }: { onChange: (v: string) => void }) {
  const [value, setValue] = useState("/home/mael/a.copysse");
  const change = (v: string) => { onChange(v); setValue(v); };
  return (
    <>
      <PathField label="Dónde" value={value} onChange={change} onPick={async () => "/tmp/b.copysse"} />
      <PathField label="Carpeta" value="" onChange={() => {}} onPick={async () => ""} emptyText="Ninguna" kind="folder" />
    </>
  );
}

describe("PathField", () => {
  it("nombre destacado y carpeta debajo; «Cambiar…» usa el diálogo; sin ruta, el texto de vacío", async () => {
    const onChange = vi.fn();
    const { user } = renderWithBridge(<PathHarness onChange={onChange} />);
    const group = screen.getByRole("group", { name: "Dónde" });
    expect(group).toHaveTextContent("a.copysse");
    expect(group).toHaveTextContent("en /home/mael");
    await user.click(screen.getByRole("button", { name: "Cambiar… (Dónde)" }));
    expect(onChange).toHaveBeenCalledWith("/tmp/b.copysse");
    expect(await within(group).findByText("b.copysse")).toBeInTheDocument();
    expect(screen.getByRole("group", { name: "Carpeta" })).toHaveTextContent("Ninguna");
  });
});
