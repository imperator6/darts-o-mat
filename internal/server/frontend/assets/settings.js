import { loadCatalogue } from "./catalogue.js";
import { createPreferences } from "./preferences.js";
import { AudioPlayer } from "./audio.js";

const page = document.querySelector("#presentation-settings");
if (page) {
  const catalogue = await loadCatalogue();
  const preferences = createPreferences(catalogue);
  const controls = [...page.querySelectorAll("input[name], select[name]")];
  const status = page.querySelector("[data-presentation-status]");
  const audio = new AudioPlayer();
  let previewGeneration = 0;

  function display() {
    const saved = preferences.value;
    for (const control of controls) {
      const value = control.name.split(".").reduce((object, key) => object[key], saved);
      if (control.type === "checkbox") control.checked = value;
      else control.value = value;
    }
    for (const output of page.querySelectorAll("[data-volume]")) {
      output.value = `${saved[output.dataset.volume].volume}%`;
    }
    for (const credits of page.querySelectorAll("[data-caller-credits]")) {
      credits.hidden = credits.dataset.callerCredits !== saved.caller.bundle;
    }
    status.hidden = !preferences.sessionOnly;
    status.textContent = preferences.sessionOnly ? page.dataset.sessionOnly : "";
  }

  for (const control of controls) {
    control.addEventListener("input", () => {
      preferences.update(saved => {
        const path = control.name.split(".");
        const field = path.pop();
        const parent = path.reduce((object, key) => object[key], saved);
        parent[field] = control.type === "checkbox" ? control.checked :
          control.type === "range" ? Number(control.value) : control.value;
      });
    });
  }
  preferences.subscribe(display);
  window.addEventListener("storage", event => preferences.storageChanged(event));
  page.addEventListener("click", async event => {
    const button = event.target.closest("[data-preview]");
    if (!button) return;
    if (button.dataset.preview === "animations") {
      previewGeneration++;
      audio.cancel();
      previewAnimation();
      return;
    }
    const generation = ++previewGeneration;
    audio.cancel();
    try {
      await audio.unlock();
      if (generation !== previewGeneration) return;
      const saved = preferences.value;
      // An explicit preview overrides live enable/mute without changing them.
      audio.setVolumes(saved.caller.volume, saved.effects.volume);
      if (button.dataset.preview === "caller") {
        const caller = catalogue.callers.find(bundle => bundle.id === saved.caller.bundle);
        if (caller) await audio.playCaller(caller, caller.preview);
      } else {
        audio.playEffect("visit.180", saved.effects.bundle);
      }
    } catch (error) {
      if (generation === previewGeneration && error.name !== "AbortError") {
        status.hidden = false;
        status.textContent = page.dataset.audioBlocked;
      }
    }
  });
  // The same trusted treatments as the game page, on sample content; a new preview
  // replaces the old one, and nothing is saved or sent.
  let sampleCount = 0;
  function previewAnimation() {
    const stage = page.querySelector("[data-animation-preview]");
    const saved = preferences.value;
    stage.replaceChildren();
    if (!saved.animations.enabled) return;
    const reduced = matchMedia("(prefers-reduced-motion: reduce)").matches;
    const subtle = reduced || saved.animations.intensity === "subtle";
    const sample = document.createElement("div");
    const bust = ++sampleCount % 2 === 0;
    sample.textContent = bust ? stage.dataset.sampleBust : "180!";
    sample.className = "font-number font-extrabold uppercase leading-none text-outline " +
      (bust ? "text-board-red " : "text-amber-300 ");
    sample.style.fontSize = subtle ? "3rem" : "4.5rem";
    if (!reduced) sample.classList.add(saved.animations.bundle === "minimal" ? "animate-dart-in" : "animate-celebrate");
    stage.append(sample);
  }

  window.addEventListener("pagehide", () => { previewGeneration++; audio.cancel(); });
  display();
}
