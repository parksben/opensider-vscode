import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "../sidepanel/styles.css";
import "./editor.css";
import { EditorPage } from "./EditorPage";

const boot = window.__opensiderEditor;
if (boot) {
  document.documentElement.lang = boot.locale === "zh" ? "zh-CN" : "en";
  document.documentElement.dataset.theme = boot.theme === "light" ? "light" : "dark";
}

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <EditorPage />
  </StrictMode>,
);
