import test from "node:test";
import assert from "node:assert/strict";
import { createReconciler } from "./reconciler.js";
import { chooseCalls, chooseEffect, createSpeechQueue, maxPending } from "./policy.js";

const fact = (id, extra = {}) => ({ id, kind: "dart-thrown", ...extra });
const entry = (n, ...facts) => ({ key: `k${n}`, prefix: `p${n}`, facts });
const snapshot = (entries, extra = {}) => ({
  version: 1, game: 1, epoch: "e", entries, lifecycle: [], anchor: "a", checkoutReady: false, ...extra,
});

test("first view and game switch are silent baselines", () => {
  const r = createReconciler();
  assert.equal(r.process(snapshot([entry(1, fact("a"))])).action, "baseline");
  assert.equal(r.process(snapshot([entry(1, fact("a"))], { game: 2 })).action, "baseline");
});

test("an identical snapshot replays nothing", () => {
  const r = createReconciler();
  const s = snapshot([entry(1, fact("a"))]);
  r.process(s);
  assert.equal(r.process(s).action, "same");
});

test("appended entries dispatch in order, once", () => {
  const r = createReconciler();
  r.process(snapshot([entry(1, fact("a"))]));
  const next = snapshot([entry(1, fact("a")), entry(2, fact("b")), entry(3, fact("c"))]);
  const result = r.process(next);
  assert.equal(result.action, "dispatch");
  assert.deepEqual(result.groups.map(group => group.map(f => f.id)), [["b"], ["c"]]);
  assert.equal(r.process(next).action, "same");
});

test("undo and correction reset silently and are not replayed later", () => {
  const r = createReconciler();
  r.process(snapshot([entry(1, fact("a")), entry(2, fact("b"))]));
  assert.equal(r.process(snapshot([entry(1, fact("a"))])).action, "reset");
  assert.equal(r.process(snapshot([entry(1, fact("a")), entry(3, fact("c"))])).action, "dispatch");
  const corrected = snapshot([entry(1, fact("a")), { ...entry(3, fact("c2")), prefix: "px" }]);
  assert.equal(r.process(corrected).action, "reset");
  assert.equal(r.process(corrected).action, "same");
});

test("a changed epoch is a reset", () => {
  const r = createReconciler();
  r.process(snapshot([entry(1, fact("a"))]));
  assert.equal(r.process(snapshot([entry(1, fact("a"))], { epoch: "other" })).action, "reset");
});

test("recovery makes the next snapshot a baseline", () => {
  const r = createReconciler();
  r.process(snapshot([entry(1, fact("a"))]));
  r.recover();
  assert.equal(r.process(snapshot([entry(1, fact("a")), entry(2, fact("b"))])).action, "baseline");
});

test("a lifecycle start dispatches live, and a stale checkout does not", () => {
  const r = createReconciler();
  r.process(snapshot([]));
  const start = snapshot([], {
    anchor: "n", checkoutReady: true,
    lifecycle: [fact("s", { kind: "turn-started", category: "checkout", caller: "checkout.40", anchor: "n" })],
  });
  assert.equal(r.process(start).action, "dispatch");
  const stale = snapshot([entry(1, fact("c", { category: "checkout", caller: "checkout.32", anchor: "old" }))],
    { anchor: "n", checkoutReady: true });
  assert.equal(r.process(stale).action, "same");
});

test("an outcome beats a bust, a 180 and a dart", () => {
  const facts = [{ effect: "triple" }, { effect: "visit.180" }, { effect: "win.leg" }, { effect: "bust" }];
  assert.equal(chooseEffect(facts), "win.leg");
  assert.equal(chooseEffect([{ effect: "visit.high" }, { effect: "double" }]), "visit.high");
  assert.equal(chooseEffect([{ kind: "x" }]), null);
});

test("a disabled win falls back to the total, a disabled total to the dart", () => {
  const group = [
    { caller: "dart.t20", category: "darts" },
    { caller: "total.60", category: "totals" },
    { caller: "win.leg", category: "wins" },
    { caller: "checkout.40", category: "checkout" },
  ];
  const on = { darts: true, totals: true, wins: true, checkout: true };
  assert.deepEqual(chooseCalls(group, on).map(f => f.caller), ["win.leg", "checkout.40"]);
  assert.deepEqual(chooseCalls(group, { ...on, wins: false }).map(f => f.caller), ["total.60", "checkout.40"]);
  assert.deepEqual(chooseCalls(group, { ...on, wins: false, totals: false, checkout: false })
    .map(f => f.caller), ["dart.t20"]);
});

test("speech is serialized, bounded and never interrupts", async () => {
  const played = [];
  const dropped = [];
  let release;
  const gate = new Promise(resolve => { release = resolve; });
  const queue = createSpeechQueue({
    play: async item => { played.push(item.name); if (item.name === "first") await gate; },
    onDrop: item => dropped.push(item.name),
  });
  const add = (name, category) => queue.add({ name, category, eligible: () => true });
  add("first", "darts");
  for (let i = 0; i < maxPending; i++) add(`dart${i}`, "darts");
  add("win", "wins");
  assert.deepEqual(dropped, ["dart0"]);
  assert.deepEqual(played, ["first"]);
  add("late dart", "darts");
  assert.equal(dropped.at(-1) !== undefined, true);
  release();
  await new Promise(resolve => setTimeout(resolve, 20));
  assert.equal(played.at(-1) === "win" || played.includes("win"), true);
});

test("a call that waited too long or is no longer eligible is dropped", async () => {
  let time = 0;
  const played = [];
  const dropped = [];
  let release;
  const gate = new Promise(resolve => { release = resolve; });
  const queue = createSpeechQueue({
    now: () => time,
    play: async item => { played.push(item.name); await item.wait; },
    onDrop: item => dropped.push(item.name),
  });
  queue.add({ name: "a", category: "darts", eligible: () => true, wait: gate });
  queue.add({ name: "old", category: "darts", eligible: () => true });
  queue.add({ name: "gone", category: "checkout", eligible: () => false });
  time = 6000;
  release();
  await new Promise(resolve => setTimeout(resolve, 20));
  assert.deepEqual(played, ["a"]);
  assert.deepEqual(dropped.sort(), ["gone", "old"]);
});
