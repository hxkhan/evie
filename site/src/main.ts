// The home page: one runnable example with a tab for each thing it shows.
import "./common";
import { mountLive } from "./live";

const host = document.querySelector<HTMLElement>(".demo .live");
const tabs = [...document.querySelectorAll<HTMLButtonElement>(".demo__tab")];
if (host && tabs.length > 0) {
  const source = (id: string) => (document.getElementById(`demo-${id}`)?.textContent ?? "").replace(/^\n/, "").trimEnd();
  const notes = [...document.querySelectorAll<HTMLElement>(".demo__note")];
  const live = mountLive(host);

  const show = (tab: HTMLButtonElement, runIt: boolean) => {
    const id = tab.dataset.demo!;
    for (const t of tabs) t.setAttribute("aria-selected", String(t === tab));
    for (const n of notes) n.hidden = n.dataset.demo !== id;
    live.setName(`${id}.ev`);
    live.setCode(source(id), true);
    if (runIt) live.run();
  };

  tabs.forEach((tab, i) => {
    tab.addEventListener("click", () => show(tab, true));
    tab.addEventListener("keydown", (e) => {
      const step = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0;
      if (!step) return;
      const next = tabs[(i + step + tabs.length) % tabs.length];
      next.focus();
      show(next, true);
    });
  });
}
