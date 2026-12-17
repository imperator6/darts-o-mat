// The game page's presentation: sounds, caller and animations for the facts of the
// board's snapshot (data-presentation). Everything is local to this browser.
import { loadCatalogue } from "./catalogue.js";
import { createPreferences } from "./preferences.js";
import { AudioPlayer } from "./audio.js";
import { bindSoundControls } from "./sound-controls.js";
import { createReconciler } from "./reconciler.js";
import { chooseCalls, chooseEffect, createSpeechQueue } from "./policy.js";

const freshFor = 2500; // ms, as long as the longest transient animation

const fallbackCatalogue = {
  callers: [],
  effects: [{ id: "classic" }, { id: "quiet" }],
  animations: [{ id: "classic" }, { id: "minimal" }],
};

function readSnapshot() {
  const board = document.querySelector("#board[data-presentation]");
  if (!board) return null;
  try { return JSON.parse(board.dataset.presentation); } catch { return null; }
}

async function start() {
  let catalogue = fallbackCatalogue;
  try { catalogue = await loadCatalogue(); } catch { /* Effects and animations still work. */ }
  const preferences = createPreferences(catalogue);
  const audio = new AudioPlayer();
  const reconciler = createReconciler();
  const toggle = document.querySelector("#sound-toggle");
  const reducedMotion = matchMedia("(prefers-reduced-motion: reduce)");
  let freshStart = 0;
  let epoch = 0; // a cancellation invalidates every call queued or loading before it

  const queue = createSpeechQueue({
    play: item => item.run(),
  });

  function cancelSpeech() {
    epoch++;
    queue.clear();
    audio.cancel();
  }

  function applyPreferences() {
    const saved = preferences.value;
    const root = document.documentElement;
    root.dataset.animations = saved.animations.enabled ? saved.animations.bundle : "off";
    root.dataset.intensity = reducedMotion.matches ? "subtle" : saved.animations.intensity;
    audio.setVolumes(saved.caller.enabled ? saved.caller.volume : 0,
      saved.effects.enabled ? saved.effects.volume : 0, saved.masterMute);
    if (!saved.caller.enabled || saved.masterMute) cancelSpeech();
    updateToggle();
  }

  function updateToggle() {
    if (!toggle) return;
    const saved = preferences.value;
    toggle.hidden = false;
    toggle.textContent = saved.masterMute ? toggle.dataset.off :
      audio.ready ? toggle.dataset.on : toggle.dataset.blocked;
  }

  function markFresh() {
    const board = document.querySelector("#board");
    const elapsed = performance.now() - freshStart;
    if (!board || elapsed >= freshFor || !preferences.value.animations.enabled) return;
    board.dataset.fresh = "";
    board.style.setProperty("--fresh-delay", `${-Math.round(elapsed)}ms`);
  }

  function unfresh() {
    freshStart = 0;
    const board = document.querySelector("#board");
    if (board) {
      delete board.dataset.fresh;
      delete board.dataset.outcome;
    }
  }

  function speak(fact) {
    const saved = preferences.value;
    const bundle = catalogue.callers.find(caller => caller.id === saved.caller.bundle);
    if (!saved.caller.enabled || !bundle?.cues[fact.caller]) return;
    const generation = epoch;
    // A checkout requirement is only spoken while it is still the turn that throws.
    const eligible = () => {
      if (generation !== epoch) return false;
      if (fact.category !== "checkout") return true;
      const snapshot = readSnapshot();
      return snapshot?.checkoutReady === true && snapshot.anchor === fact.anchor;
    };
    queue.add({
      category: fact.category,
      eligible,
      run: () => audio.playCaller(bundle, [fact.caller], eligible),
    });
  }

  function present(groups) {
    const saved = preferences.value;
    let outcome = false;
    for (const group of groups) {
      const effect = chooseEffect(group);
      if (effect?.startsWith("win.")) outcome = true;
      if (effect && saved.effects.enabled && audio.ready) audio.playEffect(effect, saved.effects.bundle);
      if (audio.ready) for (const fact of chooseCalls(group, saved.caller.categories)) speak(fact);
    }
    freshStart = performance.now();
    markFresh();
    const board = document.querySelector("#board");
    if (board && outcome) board.dataset.outcome = "";
  }

  function handleBoard() {
    const snapshot = readSnapshot();
    if (!snapshot) return;
    if (document.hidden) reconciler.recover();
    const { action, groups } = reconciler.process(snapshot);
    if (action === "dispatch" && !document.hidden) {
      present(groups);
    } else if (action === "reset") {
      cancelSpeech();
      unfresh();
    } else {
      // The same or a recovered board: effects of a recent dart continue where they were.
      markFresh();
    }
  }

  bindSoundControls({ audio, preferences, toggle, document, update: updateToggle });
  preferences.subscribe(applyPreferences);
  window.addEventListener("storage", event => preferences.storageChanged(event));
  reducedMotion.addEventListener("change", applyPreferences);

  document.addEventListener("htmx:afterSwap", handleBoard);
  for (const type of ["htmx:sseError", "htmx:sendError", "htmx:responseError"]) {
    document.addEventListener(type, () => { reconciler.recover(); cancelSpeech(); });
  }
  document.addEventListener("visibilitychange", () => {
    reconciler.recover();
    cancelSpeech();
    if (!document.hidden) handleBoard();
  });
  window.addEventListener("pagehide", cancelSpeech);

  applyPreferences();
  handleBoard();
}

if (document.querySelector("#board[data-presentation]")) await start();
