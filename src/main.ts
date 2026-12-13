import { mount } from "svelte";
import App from "./App.svelte";
import "./style.css";
mount(App, { target: document.querySelector("#app")! });
navigator.serviceWorker?.register("/sw.js");

// iOS resizes the visual viewport independently of the layout viewport.
const viewport = window.visualViewport;
function fitKeyboard() {
  if (!viewport || viewport.scale !== 1) return;
  document.documentElement.style.setProperty(
    "--screen",
    viewport.height + "px",
  );
  document.documentElement.style.setProperty(
    "--top",
    viewport.offsetTop + "px",
  );
}
viewport?.addEventListener("resize", fitKeyboard);
viewport?.addEventListener("scroll", fitKeyboard);
fitKeyboard();
