(() => {
  const key = "darts-o-mat-caller";
  const notice = document.getElementById("caller-storage");
  let pageSettings;

  function storageBlocked() {
    if (notice) notice.hidden = false;
  }

  function read() {
    if (pageSettings) return pageSettings;
    try {
      return localStorage.getItem(key);
    } catch {
      storageBlocked();
      return null;
    }
  }

  window.callerPreferences = (voices) => {
    let saved;
    try {
      saved = JSON.parse(read());
    } catch {
      // Ignore malformed preferences.
    }
    const voice = voices.includes(saved?.voice) ? saved.voice : voices[0] || "";
    return {
      enabled: !!voice && saved?.enabled === true,
      darts: !!voice && saved?.darts === true,
      voice,
      volume: Number.isFinite(saved?.volume)
        ? Math.max(0, Math.min(100, Math.round(saved.volume)))
        : 50,
    };
  };

  const enabled = document.getElementById("caller-enabled");
  if (!enabled) return;
  const darts = document.getElementById("caller-darts");
  const voice = document.getElementById("caller-voice");
  const volume = document.getElementById("caller-volume");
  const percent = document.getElementById("caller-percent");
  const initial = window.callerPreferences(Array.from(voice.options, option => option.value));
  enabled.checked = initial.enabled;
  darts.checked = initial.darts;
  voice.value = initial.voice;
  volume.value = initial.volume;

  function showVolume() {
    percent.textContent = percent.textContent.replace(/\d+/, volume.value);
  }

  function save() {
    showVolume();
    const settings = JSON.stringify({
      enabled: enabled.checked,
      darts: darts.checked,
      voice: voice.value,
      volume: Number(volume.value),
    });
    try {
      localStorage.setItem(key, settings);
      pageSettings = null;
      notice.hidden = true;
    } catch {
      pageSettings = settings;
      storageBlocked();
    }
  }

  showVolume();
  enabled.addEventListener("change", save);
  darts.addEventListener("change", save);
  voice.addEventListener("change", save);
  volume.addEventListener("input", save);
})();
