// Autoplay permission belongs to this document; master mute is a saved choice.
// In particular, unlocking a fresh game's audio must not save a mute.
export function bindSoundControls({ audio, preferences, toggle, document, update }) {
  async function unlock() {
    try { await audio.unlock(); } catch { /* The browser may still require interaction. */ }
    update();
  }

  function interact(event) {
    // Let the button handle its own gesture. Otherwise pointerdown could unlock
    // first and its following click would look like a request to mute.
    if (!toggle?.contains(event.target)) void unlock();
  }
  for (const type of ["pointerdown", "keydown"]) {
    document.addEventListener(type, interact, { passive: true });
  }
  toggle?.addEventListener("click", async () => {
    if (preferences.value.masterMute) {
      preferences.update(saved => { saved.masterMute = false; });
      await unlock();
    } else if (!audio.ready) {
      await unlock();
    } else {
      preferences.update(saved => { saved.masterMute = true; });
    }
    update();
  });

  // An allowed site may resume immediately; a blocked one retains its truthful
  // "Click for sound" state without changing the saved preference or queuing cues.
  void unlock();
}
