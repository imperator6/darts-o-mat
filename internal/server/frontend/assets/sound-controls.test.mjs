import test from "node:test";
import assert from "node:assert/strict";
import { bindSoundControls } from "./sound-controls.js";
import { createPreferences } from "./preferences.js";

const catalogue = { callers: [], effects: [{ id: "classic" }], animations: [{ id: "classic" }] };

function fixture(storage = new Map()) {
  const listeners = new Map();
  const document = { addEventListener(type, fn) { listeners.set(type, fn); } };
  const toggle = {
    addEventListener(type, fn) { this[type] = fn; },
    contains(target) { return target === this; },
  };
  const preferences = createPreferences(catalogue, { storage: {
    getItem: key => storage.get(key) ?? null,
    setItem: (key, value) => storage.set(key, value),
  } });
  const audio = {
    ready: false, allowed: false, attempts: 0,
    async unlock() {
      this.attempts++;
      if (!this.allowed) throw new Error("Autoplay blocked");
      this.ready = true;
    },
  };
  bindSoundControls({ audio, preferences, toggle, document, update() {} });
  return { audio, preferences, toggle, listeners, storage };
}

for (const gesture of ["pointerdown", "keydown"]) {
  test(`${gesture} then button click unlocks without muting; next click mutes`, async () => {
    const f = fixture();
    const before = f.preferences.value;
    f.audio.allowed = true;
    f.listeners.get(gesture)({ target: f.toggle });
    assert.equal(f.audio.ready, false, "button gesture must not unlock before click");
    await f.toggle.click();
    assert.equal(f.audio.ready, true);
    assert.deepEqual(f.preferences.value, before, "unlock must not change any preferences");
    await f.toggle.click();
    assert.equal(f.preferences.value.masterMute, true);
    await f.toggle.click();
    assert.deepEqual(f.preferences.value, before, "unmute preserves channel choices");
  });
}

test("new game keeps saved sound enabled even though its context needs unlocking", async () => {
  const first = fixture();
  first.audio.allowed = true;
  await first.toggle.click();
  first.preferences.update(saved => { saved.caller.enabled = true; });
  const next = fixture(first.storage);
  assert.equal(next.preferences.value.masterMute, false);
  assert.equal(next.audio.ready, false);
  next.audio.allowed = true;
  await next.toggle.click();
  assert.equal(next.preferences.value.masterMute, false);
  assert.equal(next.preferences.value.caller.enabled, true);
});

test("refused unlock does not save mute; other page interactions can unlock", async () => {
  const f = fixture();
  await f.toggle.click();
  assert.equal(f.preferences.value.masterMute, false);
  assert.equal(f.audio.ready, false);
  f.audio.allowed = true;
  f.listeners.get("pointerdown")({ target: {} });
  assert.equal(f.audio.ready, true);
  assert.equal(f.preferences.value.masterMute, false);
});
