import type { ChatMessage } from "../../bridge/chatTypes";
import { chatBlocks, olderRanges, preview, stepsTitle } from "./chatBlocks";

const m = (n: number, extra: Partial<ChatMessage>): ChatMessage => ({ n, role: "assistant", at: "", kind: "text", text: `m${n}`, toolName: "", truncated: false, sidechain: false, ...extra });

describe("chatBlocks: lo dicho a la vista, lo demás plegado", () => {
  it("junta los pasos seguidos (razonamiento, herramientas, sistema y subagentes) y deja lo dicho", () => {
    const blocks = chatBlocks([m(1, { role: "user" }), m(2, { kind: "thinking" }), m(3, { kind: "tool_use", toolName: "Bash" }), m(4, { kind: "tool_result", role: "tool", toolName: "Bash" }),
      m(5, {}), m(6, { sidechain: true }), m(7, { kind: "system", role: "system" })]);
    expect(blocks.map((b) => (b.kind === "said" ? b.message.n : b.messages.map((x) => x.n)))).toEqual([1, [2, 3, 4], 5, [6, 7]]);
    expect(blocks[1]!.kind === "steps" && stepsTitle(blocks[1]!.messages)).toBe("3 pasos: razonamiento y Bash");
  });

  it("el principio de un texto, en una línea y cortado", () => {
    expect(preview("uno\n  dos")).toBe("uno dos");
    expect(preview("x".repeat(500))).toBe(`${"x".repeat(70)}…`);
  });

  it("los tramos anteriores llegan hasta la cola, también si la conversación creció", () => {
    expect(olderRanges([], 101)).toEqual([]);
    expect(olderRanges([1, 51], 101)).toEqual([{ from: 1, to: 50 }, { from: 51, to: 100 }]);
    expect(olderRanges([51], 121)).toEqual([{ from: 51, to: 120 }]);
    expect(olderRanges([51], 40)).toEqual([]);
  });
});
