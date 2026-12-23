const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { join } = require("node:path");
const { test } = require("node:test");
const { setImmediate: flush } = require("node:timers/promises");
const vm = require("node:vm");

function game() {
  const events = {};
  const played = [];
  const stored = new Map();
  const node = () => ({ connect: next => next, gain: {} });
  const context = {
    state: "running",
    createGain: node,
    createDynamicsCompressor: () => ({ ...node(), threshold: {}, knee: {}, ratio: {}, attack: {}, release: {} }),
    decodeAudioData: async data => data,
    createBufferSource: () => ({
      ...node(),
      start() { played.push(this.buffer); this.onended(); },
      stop() { this.onended(); },
    }),
  };
  const page = {
    AbortController,
    performance: { now: () => 30 },
    localStorage: {
      getItem: key => stored.get(key) ?? null,
      setItem: (key, value) => stored.set(key, value),
      removeItem: key => stored.delete(key),
    },
    AudioContext: function () { return context; },
    addEventListener: (name, fn) => { events[name] = fn; },
    callerPreferences: () => ({enabled:true, voice:"joey", volume:50}),
    fetch: async path => ({
      ok: true,
      json: async () => ({"dart.t20":["triple","20"], "total.60":["60"], "checkout.40":["need","40"]}),
      arrayBuffer: async () => path.split("/").pop(),
    }),
    getElementById: id => id === "board" ? page.board : null,
    querySelector: () => ({dataset:{voices:"joey"}}),
    swap(id, caller, checkout, dart) {
      page.board = {dataset:{soundId:String(id), caller, checkout, dart}, style:{setProperty(){}}};
      events["htmx:load"]();
    },
  };
  page.window = page.document = page;
  vm.runInNewContext(readFileSync(join(__dirname, "../sounds.js"), "utf8"), page);
  page.swap(1, "total.60");
  return { page, played, events, context };
}

test("optional field precedes the total once, even with a live echo", async () => {
  const { page, played } = game();
  page.callerPreferences = () => ({ enabled: true, darts: true, voice: "joey", volume: 50 });
  page.swap(2, "total.60", null, "dart.t20");
  page.swap(2, "total.60", null, "dart.t20");
  await flush();
  assert.deepEqual(played, ["triple", "20", "60"]);
});

test("reload, merged events, echoes and missing recordings", async () => {
  const { page, played } = game();
  assert.equal(page.board.dataset.fresh, undefined);
  page.swap(5, "total.60", "checkout.40");
  page.swap(5, "total.60", "checkout.40");
  await flush();
  assert.deepEqual(played, ["60", "need", "40"]);
  page.swap(6, "total.80");
  await flush();
  assert.equal(played.length, 3);
});

test("corrections, undo and recovery invalidate pending clips", async () => {
  const { page, played, events } = game();
  page.swap(2, "total.60");
  page.swap(2, "total.80");
  assert.equal(page.board.dataset.fresh, undefined);
  page.swap(3, "total.60");
  events["htmx:sseError"]();
  page.swap(6, "total.60");
  page.hidden = true;
  events.visibilitychange();
  page.swap(7, "total.60");
  page.hidden = false;
  events.visibilitychange();
  await flush();
  assert.deepEqual(played, []);
  page.swap(8, "total.60");
  await flush();
  assert.deepEqual(played, ["60"]);
  page.swap(9, "total.60");
  page.localStorage.setItem("darts-o-mat-sound", "off");
  page.swap(8);
  await flush();
  assert.equal(page.board.dataset.fresh, undefined);
  assert.deepEqual(played, ["60"]);
});

test("unlock, mute and newer darts never replay stale speech", async () => {
  const { page, played, events, context } = game();
  context.state = "suspended";
  context.resume = async () => {};
  page.swap(2, "total.60");
  context.state = "running";
  page.swap(2, "total.60");
  page.swap(3, "total.60");
  events.click({target:{closest: () => true}});
  await flush();
  assert.deepEqual(played, []);
  page.localStorage.setItem("darts-o-mat-sound", "on");
  events.storage({key:"darts-o-mat-sound"});
  let finish;
  context.decodeAudioData = () => new Promise(resolve => { finish = resolve; });
  page.swap(4, null, "checkout.40");
  await flush();
  page.swap(5);
  finish("need");
  await flush();
  assert.deepEqual(played, []);
});
