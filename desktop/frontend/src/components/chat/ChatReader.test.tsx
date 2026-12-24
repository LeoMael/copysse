import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { useEffect } from "react";
import type { Bridge } from "../../bridge/api";
import { BridgeProvider, useQueryCache } from "../../bridge/context";
import type { ChatMessage, ChatPage } from "../../bridge/chatTypes";
import { createMockBridge } from "../../bridge/mock";
import type { QueryCache } from "../../lib/queryCache";
import { renderWithBridge } from "../../test/render";
import { ToastProvider } from "../toasts/ToastProvider";
import { ChatReader } from "./ChatReader";
import type { ChatSource } from "./chatSource";

const REF = { tool: "claude", account: "personal", id: "7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6" };
const EVIL = '<img src=x onerror="alert(1)"> https://malo.example/pulsa [pulsa](javascript:alert(1))';

function said(n: number, text: string, role: "user" | "assistant" = "user"): ChatMessage {
  return { n, role, at: "2026-11-14T09:12:00Z", kind: "text", text, toolName: "", truncated: false, sidechain: false };
}

function showing(page: Partial<ChatPage>): Bridge {
  const bridge = createMockBridge({ delayMs: 0 });
  return { ...bridge, ChatShow: async (ref) => ({ chat: (await bridge.ChatInfo(ref)).chat, warnings: [], page: { messages: [], total: 0, more: false, next: 0, badLines: 0, ...page } }) };
}

const reader = (bridge?: Bridge) => renderWithBridge(<ChatReader source={{ kind: "local", ref: REF }} agent="Claude Code" />, bridge);
const box = () => screen.getByRole("region", { name: "Mensajes del chat" });

function Opener({ source, open, onCache }: { source: ChatSource; open: boolean; onCache: (c: QueryCache) => void }) {
  const cache = useQueryCache();
  useEffect(() => onCache(cache), [cache, onCache]);
  return open ? <ChatReader source={source} agent="Claude Code" /> : null;
}

describe("ChatReader: memoria", () => {
  it("al cerrarlo no queda guardada ninguna página leída, ni al abrir y cerrar muchas veces", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    let cache!: QueryCache;
    const view = (open: boolean) => (
      <BridgeProvider bridge={bridge}><ToastProvider><Opener source={{ kind: "local", ref: REF }} open={open} onCache={(c) => { cache = c; }} /></ToastProvider></BridgeProvider>
    );
    const { rerender, container } = render(view(true));
    for (let i = 0; i < 5; i++) {
      rerender(view(true));
      fireEvent.click(await screen.findByRole("button", { name: "Ver anteriores" }));
      await screen.findByText(/se ven desde la 66/);
      await waitFor(() => expect(cache.size).toBe(2));
      rerender(view(false));
      await waitFor(() => expect(cache.size).toBe(0));
      expect(container.querySelector("li")).toBeNull();
    }
  });
});

describe("ChatReader: leer un chat", () => {
  it("empieza por los últimos y «Ver anteriores» trae el resto por páginas, sin repetir ninguno", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const show = vi.spyOn(bridge, "ChatShow");
    const { user, container } = reader(bridge);
    expect(await screen.findByText(/465 entradas · se ven desde la 266/)).toBeInTheDocument();
    expect(show).toHaveBeenCalledWith(REF, -200, 200);
    await user.click(screen.getByRole("button", { name: "Ver anteriores" }));
    await waitFor(() => expect(show).toHaveBeenCalledWith(REF, 66, 200));
    expect(await screen.findByText(/se ven desde la 66/)).toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "Ver anteriores" }));
    await waitFor(() => expect(show).toHaveBeenCalledWith(REF, 1, 65));
    expect(await screen.findByText("Aquí empieza la conversación")).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: "Ver anteriores" })).toBeNull();
    expect(box()).toHaveFocus();
    await waitFor(() => expect(container.querySelectorAll('[data-role="user"]')).toHaveLength(58));
  });

  it("distingue lo tuyo de lo del agente y pliega razonamiento y herramientas", async () => {
    const { user } = reader();
    expect((await screen.findAllByText("Tú")).length).toBeGreaterThan(0);
    expect(screen.getAllByText("Claude Code").length).toBeGreaterThan(0);
    expect(screen.queryByText(/src\/auth\/session\.ts:41/)).toBeNull();
    const steps = screen.getAllByRole("button", { name: "3 pasos: razonamiento y Bash" });
    await user.click(steps[0]!);
    const result = await screen.findByRole("button", { name: /^Resultado de Bash/ });
    expect(result).toHaveAttribute("aria-expanded", "false");
    await user.tab();
    expect(screen.getByRole("button", { name: /^Razonamiento/ })).toHaveFocus();
    await user.keyboard("{Enter}");
    expect(screen.getByRole("group", { name: "Razonamiento" })).toHaveTextContent("Primero miro dónde se guarda el token renovado.");
    await user.click(result);
    expect(screen.getByRole("group", { name: "Resultado de Bash" })).toHaveTextContent("<script>alert(1)</script>");
    expect(document.querySelector("script, img, a")).toBeNull();
  });

  it("el texto es siempre texto: ni HTML, ni enlaces que se pulsen, y conserva los saltos de línea", async () => {
    reader(showing({ messages: [said(1, EVIL), said(2, "uno\n\ndos", "assistant")], total: 2 }));
    expect(await screen.findByText(EVIL)).toBeInTheDocument();
    expect(box().querySelector("img, a, script, iframe")).toBeNull();
    expect(screen.getByText(/uno\s+dos/)).toHaveClass("whitespace-pre-wrap");
  });

  it("la zona se recorre con el teclado; un texto cortado y las líneas raras se dicen", async () => {
    reader(showing({ messages: [{ ...said(1, "largo"), truncated: true }], total: 1, badLines: 2 }));
    expect(await screen.findByText(/solo el principio/)).toBeInTheDocument();
    expect(screen.getByText(/1 entrada · 2 líneas no se entendieron/)).toBeInTheDocument();
    expect(box()).toHaveAttribute("tabindex", "0");
  });

  it("si una página anterior se queda corta, el resto llega en otra", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const show = vi.fn<Bridge["ChatShow"]>(async (ref, from, limit) => {
      const t = await bridge.ChatShow(ref, from, limit);
      return from === 66 ? { ...t, page: { ...t.page, messages: t.page.messages.slice(0, 50), more: true, next: 116 } } : t;
    });
    const { user, container } = reader({ ...bridge, ChatShow: show });
    await user.click(await screen.findByRole("button", { name: "Ver anteriores" }));
    await waitFor(() => expect(show).toHaveBeenCalledWith(REF, 116, 150));
    await waitFor(() => expect(container.querySelectorAll('[data-role="user"]').length).toBe(49));
  });

  it("un fallo se dice y se puede volver a leer; sin mensajes, también se dice", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const show = vi.fn().mockRejectedValueOnce({ message: "el registro está dañado" }).mockImplementation(bridge.ChatShow);
    const { user, unmount } = reader({ ...bridge, ChatShow: show });
    const alert = await screen.findByRole("alert");
    expect(alert).toHaveTextContent("el registro está dañado");
    await user.click(within(alert).getByRole("button", { name: "Volver a leer" }));
    expect((await screen.findAllByText("Tú")).length).toBeGreaterThan(0);
    unmount();
    reader(showing({}));
    expect(await screen.findByText("Esta conversación no tiene mensajes.")).toBeInTheDocument();
  });

  it("del servidor pide páginas grandes: cada una lo baja entero", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const show = vi.spyOn(bridge, "ServerChatShow");
    const req = { server: "vps", team: "", space: "personal", tool: "claude", id: REF.id, rev: 0 };
    renderWithBridge(<ChatReader source={{ kind: "server", req }} agent="Claude Code" />, bridge);
    expect(await screen.findByText("465 entradas")).toBeInTheDocument();
    expect(show).toHaveBeenCalledTimes(1);
    expect(show).toHaveBeenCalledWith({ ...req, from: -1000, limit: 1000 });
  });
});
