import { act, renderHook, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import type { Bridge } from "../bridge/api";
import { BridgeProvider } from "../bridge/context";
import { createMockBridge } from "../bridge/mock";
import { useChatInfo, useChatPage, useChats, useChatTrash } from "./chatQueries";
import { useExtDetail, useExtFavorites, useExtList, useExtMatrix, useExtTrash, useRemoteExt, useRemoteExts, useSetFavorite } from "./extQueries";
import { useDevice, useServerChat, useServerSessions, useServerStatus, useSessionAttach } from "./sessionQueries";
import { useOperation } from "./useOperation";

function hook<T>(use: () => T, bridge: Bridge = createMockBridge({ delayMs: 0 })) {
  const wrapper = ({ children }: { children: ReactNode }) => <BridgeProvider bridge={bridge}>{children}</BridgeProvider>;
  return { bridge, ...renderHook(use, { wrapper }) };
}

describe("lecturas de la gestión", () => {
  it("con null no se pide nada", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const calls = (["ChatsList", "ChatInfo", "ChatShow", "ChatsTrash", "ExtShow", "ExtMatrix", "ExtRemoteList", "ExtRemoteShow", "ExtTrash", "ServerSessions",
      "ServerStatus", "ServerChatShow", "ServerSessionAttach"] as const).map((m) => vi.spyOn(bridge, m));
    const { result } = hook(() => [useChats(null), useChatInfo(null), useChatPage(null, 1), useChatTrash(false), useExtDetail(null), useExtMatrix(null), useRemoteExts(null, ""),
      useRemoteExt("vps", "", null), useExtTrash(false), useServerSessions(undefined), useServerStatus(null), useServerChat(null), useSessionAttach("vps", null)], bridge);
    expect(result.current.every((q) => !q.loading)).toBe(true);
    calls.forEach((c) => expect(c).not.toHaveBeenCalled());
  });

  it("una página del chat por clave: la primera sigue guardada al pedir la siguiente", async () => {
    const bridge = createMockBridge({ delayMs: 0 });
    const show = vi.spyOn(bridge, "ChatShow");
    const ref = { tool: "claude", account: "personal", id: "7f3c2a10-1b2c-4d5e-8f90-a1b2c3d4e5f6" };
    const { result } = hook(() => ({ a: useChatPage(ref, 1), b: useChatPage(ref, 201) }), bridge);
    await waitFor(() => expect(result.current.b.data?.page.messages[0]?.n).toBe(201));
    expect(result.current.a.data?.page.next).toBe(201);
    expect(show).toHaveBeenCalledTimes(2);
    expect(show).toHaveBeenCalledWith(ref, 1, 200);
  });

  it("marcar una favorita actualiza las listas que la enseñan", async () => {
    const { result } = hook(() => ({ list: useExtList(), fav: useExtFavorites(), set: useSetFavorite() }));
    const row = () => result.current.list.data?.items.find((x) => x.name === "desplegar");
    await waitFor(() => expect(row()?.favorite).toBe(false));
    await act(() => result.current.set(row()!, true));
    await waitFor(() => expect(row()?.favorite).toBe(true));
    await waitFor(() => expect(result.current.fav.data).toHaveLength(2));
  });

  it("al terminar una operación se vuelven a pedir", async () => {
    const { result } = hook(() => ({ device: useDevice(), op: useOperation() }));
    await waitFor(() => expect(result.current.device.data?.name).toBe("fedora-pc"));
    await act(() => result.current.op.run((b) => b.StartDeviceRename("torre")));
    await waitFor(() => expect(result.current.device.data?.name).toBe("torre"));
  });

  it("el estado y las sesiones del servidor por defecto", async () => {
    const { result } = hook(() => ({ s: useServerSessions(""), st: useServerStatus(""), remote: useRemoteExts("", "") }));
    await waitFor(() => expect(result.current.st.data?.copysse.needsUpdate).toBe(true));
    await waitFor(() => expect(result.current.s.data?.server).toBe("vps"));
    await waitFor(() => expect(result.current.remote.data?.exts.length).toBeGreaterThan(0));
  });

  it("un fallo se enseña y no vacía lo demás", async () => {
    const { result } = hook(() => useServerStatus(""), createMockBridge({ delayMs: 0, noServer: true, noTeams: true }));
    await waitFor(() => expect(result.current.error).toContain("No hay servidores"));
  });
});
