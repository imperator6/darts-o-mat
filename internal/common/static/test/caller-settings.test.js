const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { join } = require("node:path");
const { test } = require("node:test");
const vm = require("node:vm");

const script = new vm.Script(readFileSync(join(__dirname, "../caller-settings.js"), "utf8"));
const key = "darts-o-mat-caller";
const voices = ["joey", "daniel"];

function load(localStorage, settings = false) {
  const window = {};
  const controls = {};
  if (settings) {
    for (const name of ["enabled", "darts", "voice", "volume", "percent", "storage"]) {
      controls[name] = new EventTarget();
    }
    controls.voice.options = voices.map(value => ({ value }));
    controls.percent.textContent = "50 %";
    controls.storage.hidden = true;
  }
  const document = { getElementById: id => controls[id.slice("caller-".length)] };
  script.runInNewContext({ window, document, localStorage });
  return { ...controls, read: (ids = voices) => ({ ...window.callerPreferences(ids) }) };
}

test("game reads only valid preferences for installed voices", () => {
  const stored = new Map();
  const { read } = load({ getItem: k => stored.get(k) ?? null });
  const defaults = { enabled: false, darts: false, voice: "joey", volume: 50 };
  assert.deepEqual(read(), defaults);
  for (const bad of ["{", "null", '{"enabled":"true","volume":"0"}']) {
    stored.set(key, bad);
    assert.deepEqual(read(), defaults);
  }
  for (const [volume, expected] of [[-1, 0], [0, 0], [100, 100], [101, 100]]) {
    stored.set(key, JSON.stringify({ enabled: true, voice: "gone", volume }));
    assert.deepEqual(read(), { ...defaults, enabled: true, volume: expected });
    assert.deepEqual(read([]), { ...defaults, voice: "", volume: expected });
  }
});

test("changes survive reload without changing master mute", () => {
  const stored = new Map([["darts-o-mat-sound", "off"]]);
  const storage = { getItem: k => stored.get(k), setItem: (k, v) => stored.set(k, v) };
  const page = load(storage, true);
  page.enabled.checked = true;
  page.enabled.dispatchEvent(new Event("change"));
  assert.equal(page.read().enabled, true);
  page.voice.value = "daniel";
  page.voice.dispatchEvent(new Event("change"));
  assert.equal(page.read().voice, "daniel");
  page.volume.value = "40";
  page.volume.dispatchEvent(new Event("input"));
  assert.equal(page.percent.textContent, "40 %");
  page.darts.checked = true;
  page.darts.dispatchEvent(new Event("change"));
  assert.deepEqual(load(storage).read(), { enabled: true, darts: true, voice: "daniel", volume: 40 });
  assert.equal(load(storage, true).darts.checked, true);
  assert.equal(load(storage, true).percent.textContent, "40 %");
  assert.equal(stored.get("darts-o-mat-sound"), "off");
});

test("blocked reads or writes show a notice and keep changes on the page", () => {
  function blocked() { throw new Error("denied"); }
  for (const getItem of [blocked, () => null]) {
    const page = load({ getItem, setItem: blocked }, true);
    assert.equal(page.storage.hidden, getItem !== blocked);
    page.enabled.checked = true;
    page.enabled.dispatchEvent(new Event("change"));
    assert.equal(page.storage.hidden, false);
    assert.equal(page.read().enabled, true);
  }
});
