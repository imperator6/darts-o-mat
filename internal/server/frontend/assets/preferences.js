export const preferenceKey = "darts-o-mat-presentation";
export const legacyKey = "darts-o-mat-sound";

const boolean = (value, fallback) => typeof value === "boolean" ? value : fallback;
const volume = value => Number.isFinite(value) && value >= 0 && value <= 100 ? value : 50;

function bundle(value, choices, preferred) {
  if (choices.some(choice => choice.id === value)) return value;
  return choices.find(choice => choice.id === preferred)?.id ?? choices[0]?.id ?? "";
}

// Persisted data is untrusted. Only declared fields enter the running settings.
export function validatePreferences(value, catalogue) {
  const saved = value?.version === 1 ? value : {};
  const caller = saved.caller ?? {};
  const effects = saved.effects ?? {};
  const animations = saved.animations ?? {};
  const categories = caller.categories ?? {};
  return {
    version: 1,
    masterMute: boolean(saved.masterMute, false),
    caller: {
      enabled: boolean(caller.enabled, false),
      bundle: bundle(caller.bundle, catalogue.callers, "joey"),
      volume: volume(caller.volume),
      categories: {
        darts: boolean(categories.darts, false),
        totals: boolean(categories.totals, true),
        checkout: boolean(categories.checkout, true),
        wins: boolean(categories.wins, true),
      },
    },
    effects: {
      enabled: boolean(effects.enabled, true),
      bundle: bundle(effects.bundle, catalogue.effects, "classic"),
      volume: volume(effects.volume),
    },
    animations: {
      enabled: boolean(animations.enabled, true),
      bundle: bundle(animations.bundle, catalogue.animations, "classic"),
      intensity: animations.intensity === "full" ? "full" : "subtle",
    },
  };
}

// Inject storage for deterministic native-browser/Node fixtures. Access to the
// browser's storage property itself can throw, not just getItem and setItem.
export function createPreferences(catalogue, options = {}) {
  let storage;
  let sessionOnly = false;
  let protectedValue = false;
  let current;
  const listeners = new Set();
  try {
    storage = Object.hasOwn(options, "storage") ? options.storage : globalThis.localStorage;
    if (!storage) sessionOnly = true;
  } catch {
    sessionOnly = true;
  }

  function read() {
    let value;
    let legacy;
    protectedValue = false;
    try {
      const raw = storage?.getItem(preferenceKey);
      if (raw !== null && raw !== undefined) {
        try { value = JSON.parse(raw); } catch { /* Invalid JSON uses defaults. */ }
      }
      protectedValue = value !== null && typeof value === "object" &&
        value.version !== undefined && value.version !== 1;
      if (value?.version !== 1) legacy = storage?.getItem(legacyKey);
    } catch {
      sessionOnly = true;
    }
    current = validatePreferences(value, catalogue);
    if (value?.version !== 1 && legacy === "off") current.masterMute = true;
  }

  function notify() {
    for (const listener of listeners) listener(api.value, api.sessionOnly);
  }

  read();
  const api = {
    get value() { return structuredClone(current); },
    get sessionOnly() { return sessionOnly || protectedValue; },
    update(change) {
      const next = api.value;
      change(next);
      current = validatePreferences(next, catalogue);
      if (!sessionOnly && !protectedValue) {
        try { storage.setItem(preferenceKey, JSON.stringify(current)); }
        catch { sessionOnly = true; }
      }
      notify();
    },
    subscribe(listener) {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    storageChanged(event) {
      if ((event.key === preferenceKey || event.key === null) &&
          (!event.storageArea || event.storageArea === storage) && !sessionOnly) {
        read();
        notify();
      }
    },
  };
  return api;
}
