import { act, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { BridgeProvider } from "../bridge/context";
import { createFakeBridge } from "../test/fakeBridge";
import { useOperation } from "./useOperation";

function setup() {
  const fake = createFakeBridge();
  const wrapper = ({ children }: { children: ReactNode }) => <BridgeProvider bridge={fake.bridge}>{children}</BridgeProvider>;
  return { fake, ...renderHook(() => useOperation(), { wrapper }) };
}

describe("useOperation", () => {
  it("guarda los eventos que llegan antes del opId y descarta los de otras operaciones", async () => {
    const { fake, result } = setup();
    await act(() =>
      result.current.run(async () => {
        fake.emit({ type: "op:confirm", payload: { opId: "op-9", confirmId: "c1", question: { kind: "danger", text: "pronto" }, danger: true } });
        fake.emit({ type: "op:review", payload: { opId: "otra", lines: [{ kind: "info", text: "ajena" }] } });
        return "op-9";
      }),
    );
    expect(result.current.state.question?.question.text).toBe("pronto");
    expect(result.current.state.review).toEqual([]);
  });

  it("un rechazo de Start* termina en error con el mensaje del backend", async () => {
    const { result, fake } = setup();
    await act(() => result.current.run(() => Promise.reject({ message: "No hay sesiones." })));
    expect(result.current.state.phase).toBe("error");
    expect(result.current.state.result).toEqual([{ kind: "error", text: "No hay sesiones." }]);
    expect(fake.listeners()).toBe(0);
  });

  it("op:done deja de escuchar", async () => {
    const { result, fake } = setup();
    await act(() => result.current.run(async () => "op-1"));
    act(() => fake.emit({ type: "op:done", payload: { opId: "op-1", lines: [], resume: ["claude --resume x"] } }));
    await waitFor(() => expect(result.current.state.phase).toBe("done"));
    expect(result.current.state.resume).toEqual(["claude --resume x"]);
    expect(fake.listeners()).toBe(0);
  });
});
