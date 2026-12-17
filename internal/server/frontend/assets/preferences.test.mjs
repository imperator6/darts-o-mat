import test from "node:test";
import assert from "node:assert/strict";
import { createPreferences, validatePreferences, preferenceKey, legacyKey } from "./preferences.js";

const catalogue = {
  callers: [{ id: "joey" }, { id: "daniel" }, { id: "vicki" }],
  effects: [{ id: "classic" }, { id: "quiet" }],
  animations: [{ id: "classic" }, { id: "minimal" }],
};
function memory(initial = {}) {
  const values = new Map(Object.entries(initial));
  return {
    getItem: key => values.get(key) ?? null,
    setItem: (key, value) => values.set(key, value),
  };
}

test("conservative defaults and independent selections", () => {
  const prefs = createPreferences(catalogue, { storage: memory() });
  assert.equal(prefs.value.caller.enabled, false);
  assert.equal(prefs.value.effects.enabled, true);
  assert.equal(prefs.value.animations.intensity, "subtle");
  assert.equal(prefs.value.caller.volume, 50);
  assert.deepEqual(prefs.value.caller.categories, { darts: false, totals: true, checkout: true, wins: true });
  prefs.update(p => { p.masterMute = true; p.caller.bundle = "daniel"; });
  assert.equal(prefs.value.animations.enabled, true);
  assert.equal(prefs.value.caller.bundle, "daniel");
});

for (const legacy of ["on", "off"]) {
  test(`migrate ${legacy}, reload and never change legacy`, () => {
    const storage = memory({ [legacyKey]: legacy });
    const prefs = createPreferences(catalogue, { storage });
    assert.equal(prefs.value.masterMute, legacy === "off");
    prefs.update(p => { p.masterMute = !p.masterMute; p.effects.volume = 35; });
    const reloaded = createPreferences(catalogue, { storage });
    assert.equal(reloaded.value.masterMute, legacy !== "off");
    assert.equal(reloaded.value.effects.volume, 35);
    assert.equal(storage.getItem(legacyKey), legacy);
  });
}

test("malformed fields, absent bundles and non-numeric volume", () => {
  const validated = validatePreferences({
    version: 1, masterMute: "true",
    caller: { bundle: "absent", volume: 101, enabled: 1, categories: { wins: false } },
    effects: { bundle: "absent", volume: "10" },
    animations: { intensity: "strobe", bundle: "absent" },
  }, catalogue);
  assert.equal(validated.masterMute, false);
  assert.equal(validated.caller.bundle, "joey");
  assert.equal(validated.caller.volume, 50);
  assert.equal(validated.effects.volume, 50);
  assert.equal(validated.caller.categories.wins, false);
  assert.equal(validated.animations.intensity, "subtle");
  const noCallers = validatePreferences(validated, { ...catalogue, callers: [] });
  assert.equal(noCallers.caller.bundle, "");
  const fallback = validatePreferences(validated, { ...catalogue, callers: [{ id: "vicki" }] });
  assert.equal(fallback.caller.bundle, "vicki");
});

test("malformed JSON uses defaults and legacy choice", () => {
  const storage = memory({ [preferenceKey]: "{", [legacyKey]: "off" });
  assert.equal(createPreferences(catalogue, { storage }).value.masterMute, true);
});

test("future schema is never overwritten", () => {
  const raw = '{"version":99,"future":"preserved"}';
  const storage = memory({ [preferenceKey]: raw });
  const prefs = createPreferences(catalogue, { storage });
  prefs.update(p => { p.effects.volume = 20; });
  assert.equal(prefs.value.effects.volume, 20);
  assert.equal(prefs.sessionOnly, true);
  assert.equal(storage.getItem(preferenceKey), raw);
});

for (const failure of ["read", "write"]) {
  test(`storage ${failure} refusal retains session settings`, () => {
    const storage = memory();
    if (failure === "read") storage.getItem = () => { throw new Error("blocked"); };
    else storage.setItem = () => { throw new Error("blocked"); };
    const prefs = createPreferences(catalogue, { storage });
    prefs.update(p => { p.caller.enabled = true; });
    assert.equal(prefs.sessionOnly, true);
    assert.equal(prefs.value.caller.enabled, true);
  });
}

test("storage events update another page without playback or writes", () => {
  const storage = memory();
  const one = createPreferences(catalogue, { storage });
  const two = createPreferences(catalogue, { storage });
  let changes = 0;
  two.subscribe(() => changes++);
  one.update(p => { p.masterMute = true; });
  two.storageChanged({ key: preferenceKey, storageArea: storage });
  assert.equal(two.value.masterMute, true);
  assert.equal(changes, 1);
});
