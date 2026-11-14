import "@fontsource-variable/inter";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { createBridge } from "./bridge";
import { Root } from "./Root";
import "./styles/globals.css";

const el = document.getElementById("root");
if (!el) throw new Error("Falta #root");

void createBridge().then((bridge) => {
  createRoot(el).render(
    <StrictMode>
      <Root bridge={bridge} />
    </StrictMode>,
  );
});
