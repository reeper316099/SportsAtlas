import "../css/tokens.css";
import { parseInfo } from "./info";

declare global {
  interface Window {
    /** Injected by Wails; absent when the page is opened in a plain browser. */
    go?: { main?: { App?: { Info: () => Promise<unknown> } } };
  }
}

/** Writes text into an element if it exists. */
function setText(id: string, text: string): void {
  const element = document.getElementById(id);
  if (element) element.textContent = text;
}

/** Asks Go for the app info and draws the shell, showing an error state on failure. */
async function start(): Promise<void> {
  const app = window.go?.main?.App;
  if (!app) throw new Error("not running inside the desktop app");
  const info = parseInfo(await app.Info());
  document.title = info.name;
  setText("app-name", info.name);
  setText("disclaimer", info.disclaimer);
}

start().catch((error: unknown) => {
  setText("app-name", "Could not start");
  console.error(error);
});
