// Turns the facts of one log entry into at most one effect and a few caller cues, and
// keeps the caller's speech queue bounded and fresh. Pure logic, tested with plain data.

export const maxPending = 8;
export const maxQueueAge = 5000;

const callerRank = { wins: 3, totals: 2, checkout: 2, darts: 1 };
const effectRank = { "win.": 4, bust: 3, "visit.180": 2, "visit.high": 1 };

function rankOfEffect(effect) {
  if (effect.startsWith("win.")) return effectRank["win."];
  return effectRank[effect] ?? 0;
}

// One effect per entry: an outcome beats a bust, a 180, a high score and then any dart.
export function chooseEffect(facts) {
  let best = null;
  let bestRank = -1;
  for (const fact of facts) {
    if (!fact.effect) continue;
    const rank = rankOfEffect(fact.effect);
    if (rank > bestRank) {
      best = fact.effect;
      bestRank = rank;
    }
  }
  return best;
}

// The strongest enabled call among wins, totals and darts (a disabled win falls back to
// the visit's total, a disabled total to the dart), plus the checkout requirement.
export function chooseCalls(facts, categories) {
  let main = null;
  let checkout = null;
  for (const fact of facts) {
    if (!fact.caller || !categories[fact.category]) continue;
    if (fact.category === "checkout") {
      checkout = fact;
    } else if (!main || callerRank[fact.category] > callerRank[main.category]) {
      main = fact;
    }
  }
  return [main, checkout].filter(Boolean);
}

// Serialized speech. A playing call is never interrupted; a full queue drops the
// oldest of the lowest priority; a call that waited too long is not spoken any more.
export function createSpeechQueue({ play, now = () => Date.now(), onDrop = () => {} }) {
  let pending = [];
  let running = false;

  function priority(item) { return callerRank[item.category] ?? 1; }

  async function drain() {
    if (running) return;
    running = true;
    try {
      while (pending.length > 0) {
        const item = pending.shift();
        if (now() - item.queuedAt > maxQueueAge || !item.eligible()) {
          onDrop(item);
          continue;
        }
        try { await play(item); } catch { onDrop(item); }
      }
    } finally {
      running = false;
    }
  }

  return {
    get length() { return pending.length; },
    add(item) {
      item = { ...item, queuedAt: now() };
      if (pending.length >= maxPending) {
        const lowest = Math.min(...pending.map(priority));
        if (priority(item) < lowest) {
          onDrop(item);
          return;
        }
        const index = pending.findIndex(other => priority(other) === lowest);
        onDrop(pending.splice(index, 1)[0]);
      }
      pending.push(item);
      drain();
    },
    // Forgets what waits; the owner cancels what plays.
    clear() {
      const dropped = pending;
      pending = [];
      dropped.forEach(onDrop);
    },
  };
}
