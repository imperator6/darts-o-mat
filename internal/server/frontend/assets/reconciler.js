// Decides which facts of a presentation snapshot are new to this page. Pure logic:
// no DOM, audio or timers, so it is tested with plain data.
//
// process() returns { action, groups }. groups are the facts to present, one array per
// log entry in log order (lifecycle facts form the last group); they are empty unless
// action is "dispatch". Actions:
//   baseline  first view, other game, or recovery: everything is consumed silently
//   same      nothing new
//   dispatch  the old entries are an exact prefix of the new ones
//   reset     entries disappeared or changed (undo, correction): consumed silently,
//             the owner cancels queued audio and transient visuals
export function createReconciler() {
  let baseline = null;
  let ledger = new Set();

  function consume(snapshot) {
    for (const entry of snapshot.entries) for (const fact of entry.facts) ledger.add(fact.id);
    for (const fact of snapshot.lifecycle ?? []) ledger.add(fact.id);
  }

  function remember(snapshot) {
    baseline = { game: snapshot.game, epoch: snapshot.epoch, prefixes: snapshot.entries.map(entry => entry.prefix) };
  }

  // A checkout requirement belongs to the turn that is throwing now; any other is stale.
  function actionable(fact, snapshot) {
    return fact.category !== "checkout" || (snapshot.checkoutReady && fact.anchor === snapshot.anchor);
  }

  function isPrefix(snapshot) {
    if (baseline.epoch !== snapshot.epoch || baseline.prefixes.length > snapshot.entries.length) return false;
    return baseline.prefixes.every((prefix, i) => snapshot.entries[i].prefix === prefix);
  }

  return {
    // The next snapshot becomes a silent baseline (hidden tab, lost connection).
    recover() { baseline = null; },

    process(snapshot) {
      if (snapshot?.version !== 1 || !Array.isArray(snapshot.entries)) return { action: "ignore", groups: [] };
      if (!baseline || baseline.game !== snapshot.game) {
        ledger = new Set();
        consume(snapshot);
        remember(snapshot);
        return { action: "baseline", groups: [] };
      }
      if (!isPrefix(snapshot)) {
        consume(snapshot);
        remember(snapshot);
        return { action: "reset", groups: [] };
      }
      const groups = [];
      const fresh = facts => facts.filter(fact => !ledger.has(fact.id) && actionable(fact, snapshot));
      for (const entry of snapshot.entries.slice(baseline.prefixes.length)) groups.push(fresh(entry.facts));
      const lifecycle = fresh(snapshot.lifecycle ?? []);
      if (lifecycle.length > 0) groups.push(lifecycle);
      consume(snapshot);
      remember(snapshot);
      const any = groups.some(group => group.length > 0);
      return { action: any ? "dispatch" : "same", groups: any ? groups.filter(group => group.length > 0) : [] };
    },
  };
}
