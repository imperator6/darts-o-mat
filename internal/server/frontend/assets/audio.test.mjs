import test from "node:test";
import assert from "node:assert/strict";
import { AudioPlayer, ClipCache, decodedCacheLimit } from "./audio.js";

const parameter = () => ({
  value: 0, setValueAtTime() {}, exponentialRampToValueAtTime() {},
});
function fakeContext() {
  const context = {
    state: "running", currentTime: 0, sampleRate: 100, destination: {},
    starts: 0, decodes: 0,
    createGain() { return { gain: parameter(), connect(node) { return node; } }; },
    createDynamicsCompressor() {
      return {
        threshold: parameter(), knee: parameter(), ratio: parameter(),
        attack: parameter(), release: parameter(), connect() {},
      };
    },
    async decodeAudioData() { context.decodes++; return { length: 2, numberOfChannels: 1 }; },
    createBufferSource() {
      return {
        connect() {},
        start() { context.starts++; queueMicrotask(() => this.onended?.()); },
        stop() { this.onended?.(); },
      };
    },
    async resume() { context.state = "running"; },
  };
  return context;
}
const caller = {
  cues: { "total.180": ["one"], "checkout.40": ["one", "two"] },
  tokens: { one: "/one", two: "/two" },
};

test("lazy LRU cache accounts decoded PCM, not compressed file size", async () => {
  const context = fakeContext();
  let fetches = 0;
  const cache = new ClipCache(context, async () => { fetches++; return new Response("clip"); }, 16);
  assert.equal(fetches, 0);
  for (const url of ["/one", "/two", "/one", "/three"]) await cache.get(url);
  assert.equal(fetches, 3);
  assert.equal(cache.bytes, 16);
  assert.deepEqual([...cache.entries.keys()], ["/one", "/three"]);
  assert.equal(decodedCacheLimit, 32 * 1024 * 1024);
});

test("the default fetcher is not called with the cache as this (browsers throw Illegal invocation)", async () => {
  const original = globalThis.fetch;
  globalThis.fetch = function () {
    if (this !== undefined && this !== globalThis) throw new TypeError("Illegal invocation");
    return Promise.resolve(new Response("clip"));
  };
  try {
    const context = fakeContext();
    const player = new AudioPlayer({ contextFactory: () => context });
    await player.unlock();
    await player.playCaller(caller, ["total.180"]);
    assert.equal(context.starts, 1);
  } finally {
    globalThis.fetch = original;
  }
});

test("decode failure is not cached and does not poison another cue", async () => {
  const context = fakeContext();
  const original = context.decodeAudioData;
  context.decodeAudioData = async () => { throw new Error("bad recording"); };
  const cache = new ClipCache(context, async () => new Response("clip"));
  await assert.rejects(cache.get("/one"), /bad recording/);
  assert.equal(cache.bytes, 0);
  context.decodeAudioData = original;
  await cache.get("/two");
  assert.equal(cache.entries.size, 1);
});

test("silent before interaction; independent gains, ducking and cancellation", async () => {
  const context = fakeContext();
  let fetches = 0;
  const player = new AudioPlayer({
    contextFactory: () => context,
    fetcher: async () => { fetches++; return new Response("clip"); },
  });
  await player.playCaller(caller, ["total.180"]);
  assert.equal(fetches, 0);
  assert.equal(player.context, null);
  await player.unlock();
  player.setVolumes(35, 40);
  assert.equal(player.callerGain.gain.value, 0.35);
  assert.equal(player.effectsGain.gain.value, 2);
  player.speaking = true;
  player.mix();
  assert.equal(player.effectsGain.gain.value, 0.5);
  assert.equal(player.callerGain.gain.value, 0.35);
  player.setVolumes(35, 40, true);
  assert.equal(player.effectsGain.gain.value, 0);
  assert.equal(player.callerGain.gain.value, 0);
  player.setVolumes(35, 40);
  await player.playCaller(caller, ["checkout.40"]);
  assert.equal(context.starts, 2);
  assert.equal(player.effectsGain.gain.value, 2);
  player.cancel();
  assert.equal(player.sources.size, 0);
});

test("cancelled asynchronous decode cannot restart playback", async () => {
  const context = fakeContext();
  let finishDecode;
  let decoding;
  const enteredDecode = new Promise(resolve => { decoding = resolve; });
  context.decodeAudioData = () => {
    decoding();
    return new Promise(resolve => { finishDecode = resolve; });
  };
  const player = new AudioPlayer({
    contextFactory: () => context,
    fetcher: async () => new Response("clip"),
  });
  await player.unlock();
  const playing = player.playCaller(caller, ["total.180"]);
  await enteredDecode;
  player.cancel();
  finishDecode({ length: 2, numberOfChannels: 1 });
  await assert.rejects(playing, { name: "AbortError" });
  assert.equal(context.starts, 0);
  assert.equal(player.speaking, false);
});

test("expired work is checked again after loading, before audio starts", async () => {
  const context = fakeContext();
  let eligible = true;
  context.decodeAudioData = async () => {
    eligible = false;
    return { length: 2, numberOfChannels: 1 };
  };
  const player = new AudioPlayer({
    contextFactory: () => context, fetcher: async () => new Response("clip"),
  });
  await player.unlock();
  await player.playCaller(caller, ["total.180"], () => eligible);
  assert.equal(context.starts, 0);
});
