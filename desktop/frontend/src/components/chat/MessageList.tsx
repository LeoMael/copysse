import { memo, useMemo } from "react";
import type { ChatMessage } from "../../bridge/chatTypes";
import { chatBlocks } from "./chatBlocks";
import { SaidMessage, StepsItem } from "./MessageItem";

/** Los mensajes de una página, en orden. `agent`: el nombre visible de la herramienta. */
export const MessageList = memo(function MessageList({ messages, agent }: { messages: ChatMessage[]; agent: string }) {
  const blocks = useMemo(() => chatBlocks(messages), [messages]);
  return (
    <ol aria-label="Mensajes" className="flex flex-col gap-3">
      {blocks.map((b) => b.kind === "said"
        ? <SaidMessage key={b.message.n} message={b.message} agent={agent} />
        : <StepsItem key={b.messages[0]!.n} messages={b.messages} />)}
    </ol>
  );
});
