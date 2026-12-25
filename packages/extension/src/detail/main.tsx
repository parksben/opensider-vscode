import "../sidepanel/chrome-shim";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { applyLocale, detectBrowserLocale, readCachedLocale } from "../sidepanel/i18n";
import { installScrollbarAutoHide } from "../sidepanel/scrollbars";
import { applyThemePreference, detectBrowserTheme, readCachedTheme } from "../sidepanel/theme";
import "../sidepanel/styles.css";
import { AutomationDetail } from "./AutomationDetail";

installScrollbarAutoHide();
applyLocale(readCachedLocale() ?? detectBrowserLocale());
applyThemePreference(readCachedTheme() ?? detectBrowserTheme());

createRoot(document.getElementById("root")!).render(
  <StrictMode>
    <AutomationDetail />
  </StrictMode>,
);
