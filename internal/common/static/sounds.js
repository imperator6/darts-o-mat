// Synthesized game sounds and optional spoken scores from local voice packs.
//
// The server marks the board with the kind of the last log entry (data-sound) and its
// id (data-sound-id). A sound plays when the board is swapped in with a newer entry,
// i.e. for darts entered on this device, on other devices or by the cameras. An older
// last entry means the last one was undone. Loading the page or correcting a dart
// (same entry) makes no sound.
//
// The same newer entry marks the board data-fresh, which lets its effects play: the visit's
// score and the darts and banners flying in (see tailwind.css). A board with that entry
// again within freshFor (the own dart comes twice, as the answer and by the live stream; a
// camera warning) stays fresh and continues the effects where they were (--fresh-delay)
// instead of starting them again.
(() => {
  "use strict";

  const storageKey = "darts-o-mat-sound";
  // The sounds are mixed at moderate levels so that they don't clip each other; the bus
  // raises them all (user's wish 2026-10-18: too quiet) and the compressor limits peaks.
  const volume = 5;
  let ctx = null;
  let bus = null; // everything plays through it: louder, with a limiter against clipping
  let lastID = null;
  let lastGame, lastCue, speech, pack;
  let muted;
  let freshID = null; // the entry that came in last as a newer one, at freshAt
  let freshAt = 0;
  const freshFor = 2500; // ms, as long as the longest effect (animate-visit-score, animate-celebrate)
  let unlocking = false; // the current press allows audio that was blocked

  function enabled() {
    if (muted !== undefined) return !muted;
    try {
      const previous = JSON.parse(localStorage.getItem("darts-o-mat-presentation"));
      if (previous?.masterMute === true) setEnabled(false);
    } catch { /* Storage may be blocked or contain invalid preferences. */ }
    try {
      return localStorage.getItem(storageKey) !== "off";
    } catch {
      return !muted;
    }
  }

  function setEnabled(on) {
    muted = !on;
    try {
      localStorage.setItem(storageKey, on ? "on" : "off");
      localStorage.removeItem("darts-o-mat-presentation");
    } catch {}
  }

  // Browsers only allow audio after the user interacted with the page (click, tap, key):
  // until then the context stays suspended and sounds are lost, e.g. darts from the
  // cameras on a freshly loaded page. The toggle shows that and asks for a click.
  function audio() {
    if (!ctx) {
      const AudioContext = window.AudioContext || window.webkitAudioContext;
      if (!AudioContext) return null;
      ctx = new AudioContext();
      ctx.onstatechange = updateToggle;
      const limiter = ctx.createDynamicsCompressor();
      limiter.threshold.value = -8;
      limiter.knee.value = 6;
      limiter.ratio.value = 12;
      limiter.attack.value = 0.002;
      limiter.release.value = 0.1;
      bus = ctx.createGain();
      bus.gain.value = volume;
      bus.connect(limiter).connect(ctx.destination);
    }
    if (ctx.state === "suspended") ctx.resume().catch(() => {});
    return ctx;
  }

  function blocked() {
    return enabled() && ctx !== null && ctx.state !== "running";
  }

  // tone plays an oscillator from start (seconds from now) for dur seconds.
  function tone(freq, start, dur, { type = "sine", gain = 0.2, slideTo = 0, attack = 0.005 } = {}) {
    const a = audio();
    if (!a) return;
    const t = a.currentTime + start;
    const osc = a.createOscillator();
    const amp = a.createGain();
    osc.type = type;
    osc.frequency.setValueAtTime(freq, t);
    if (slideTo) osc.frequency.exponentialRampToValueAtTime(slideTo, t + dur);
    amp.gain.setValueAtTime(0.0001, t);
    amp.gain.exponentialRampToValueAtTime(gain, t + attack);
    amp.gain.exponentialRampToValueAtTime(0.0001, t + dur);
    osc.connect(amp).connect(bus);
    osc.start(t);
    osc.stop(t + dur + 0.05);
  }

  // noise plays filtered white noise, e.g. the thud of a dart.
  function noise(start, dur, { gain = 0.3, filter = "lowpass", freq = 900, sweepTo = 0 } = {}) {
    const a = audio();
    if (!a) return;
    const t = a.currentTime + start;
    const buffer = a.createBuffer(1, Math.ceil(a.sampleRate * dur), a.sampleRate);
    const data = buffer.getChannelData(0);
    for (let i = 0; i < data.length; i++) data[i] = Math.random() * 2 - 1;
    const src = a.createBufferSource();
    src.buffer = buffer;
    const f = a.createBiquadFilter();
    f.type = filter;
    f.frequency.setValueAtTime(freq, t);
    if (sweepTo) f.frequency.exponentialRampToValueAtTime(sweepTo, t + dur);
    const amp = a.createGain();
    amp.gain.setValueAtTime(gain, t);
    amp.gain.exponentialRampToValueAtTime(0.0001, t + dur);
    src.connect(f).connect(amp).connect(bus);
    src.start(t);
  }

  function thud() {
    noise(0, 0.07, { gain: 0.5, freq: 1200 });
    tone(150, 0, 0.12, { gain: 0.35, slideTo: 70 });
  }

  function arpeggio(notes, step, opts) {
    notes.forEach((f, i) => tone(f, i * step, step * 2.2, opts));
  }

  const C5 = 523.25, E5 = 659.25, G5 = 783.99, C6 = 1046.5, E6 = 1318.5;

  const sounds = {
    dart: thud,
    double() {
      thud();
      tone(E5, 0.05, 0.18, { type: "triangle", gain: 0.18 });
      tone(G5, 0.12, 0.22, { type: "triangle", gain: 0.18 });
    },
    triple() {
      thud();
      arpeggio([E5, G5, C6], 0.06, { type: "triangle", gain: 0.2 });
    },
    bull() {
      thud();
      tone(C6, 0.05, 0.4, { type: "sine", gain: 0.2 });
      tone(E6, 0.05, 0.4, { type: "sine", gain: 0.12 });
    },
    hit() {
      thud();
      tone(C6, 0.04, 0.25, { type: "sine", gain: 0.22 });
    },
    miss() {
      noise(0, 0.12, { gain: 0.25, freq: 400 });
      tone(220, 0, 0.35, { type: "triangle", gain: 0.25, slideTo: 90 });
    },
    bust() {
      // A sad trombone.
      [392, 370, 349].forEach((f, i) => tone(f, i * 0.32, 0.34, { type: "sawtooth", gain: 0.12, attack: 0.03 }));
      tone(330, 0.96, 0.9, { type: "sawtooth", gain: 0.12, slideTo: 300, attack: 0.03 });
    },
    180() {
      thud();
      arpeggio([C5, E5, G5, C6], 0.09, { type: "square", gain: 0.08 });
      [C5, E5, G5, C6].forEach((f) => tone(f, 0.45, 1.2, { type: "triangle", gain: 0.12, attack: 0.02 }));
    },
    win() {
      thud();
      arpeggio([C5, E5, G5, C6, E6], 0.11, { type: "square", gain: 0.08 });
      [C5, G5, C6, E6].forEach((f) => tone(f, 0.65, 1.6, { type: "triangle", gain: 0.12, attack: 0.02 }));
    },
    undo() {
      // The dart flies back out: a rising whoosh and a falling blip.
      noise(0, 0.25, { gain: 0.12, filter: "bandpass", freq: 400, sweepTo: 2500 });
      tone(660, 0.05, 0.2, { type: "triangle", gain: 0.15, slideTo: 330 });
    },
    takeout() {
      noise(0, 0.35, { gain: 0.12, filter: "bandpass", freq: 2500, sweepTo: 400 });
    },
  };

  function cancelSpeech() {
    speech?.abort();
    speech = null;
  }

  async function speak({ dart, caller, checkout }) {
    if ((!dart && !caller && !checkout) || ctx?.state !== "running") return;
    const script = document.querySelector("script[data-voices]");
    if (!script || !window.callerPreferences) return;
    const prefs = window.callerPreferences(script.dataset.voices.split(" "));
    const calls = [];
    if (prefs.darts && dart) calls.push(dart);
    if (prefs.enabled && caller) calls.push(caller);
    if (prefs.enabled && checkout) calls.push(checkout);
    if (!calls.length || !prefs.volume) return;
    speech = new AbortController();
    const { signal } = speech;
    const path = `/callers/${prefs.voice}`;
    try {
      if (pack?.path !== path) {
        const response = await fetch(path, { signal });
        if (!response.ok) throw new Error(response.statusText);
        const cues = await response.json();
        if (signal.aborted) return;
        pack = { path, cues };
      }
      for (const cue of calls) {
        for (const file of pack.cues[cue] ?? []) {
          const response = await fetch(`${path}/${file}`, { signal });
          if (!response.ok) throw new Error(response.statusText);
          const buffer = await ctx.decodeAudioData(await response.arrayBuffer());
          if (signal.aborted || !enabled() || ctx.state !== "running") return;
          const source = ctx.createBufferSource();
          source.buffer = buffer;
          const level = ctx.createGain();
          level.gain.value = prefs.volume / (100 * volume);
          source.connect(level).connect(bus);
          const stop = () => source.stop();
          signal.addEventListener("abort", stop);
          await new Promise(resolve => {
            source.onended = resolve;
            source.start();
          });
          signal.removeEventListener("abort", stop);
          if (signal.aborted) return;
        }
      }
    } catch (error) {
      if (!signal.aborted) console.warn("Caller playback failed", error);
    }
  }

  function resetBoard() {
    cancelSpeech();
    lastID = freshID = null;
    const board = document.getElementById("board");
    if (board) delete board.dataset.fresh;
  }

  function checkBoard() {
    const board = document.getElementById("board");
    if (!board || !board.dataset.soundId || document.hidden) return resetBoard();
    const { gameId, sound, dart, caller, checkout } = board.dataset;
    if (lastGame !== gameId) resetBoard();
    const cue = `${sound}:${dart}:${caller}:${checkout}`;
    const id = Number(board.dataset.soundId);
    const now = performance.now();
    if (id !== lastID || cue !== lastCue) {
      cancelSpeech();
      freshID = null;
      delete board.dataset.fresh;
    }
    if (lastID !== null && id > lastID) {
      freshID = id;
      freshAt = now;
    }
    if (id === freshID && now - freshAt < freshFor) {
      board.dataset.fresh = "";
      board.style.setProperty("--fresh-delay", `${freshAt - now}ms`);
    }
    if (lastID !== null && enabled()) {
      const play = id > lastID ? sounds[board.dataset.sound] : id < lastID ? sounds.undo : null;
      if (play) play();
      if (id > lastID) speak(board.dataset);
    }
    lastID = id;
    lastGame = gameId;
    lastCue = cue;
  }

  function updateToggle() {
    const toggle = document.getElementById("sound-toggle");
    if (!toggle) return;
    toggle.hidden = !document.getElementById("board");
    // The texts in the page's language come from the layout (data-off, data-blocked, data-on).
    toggle.textContent = !enabled() ? toggle.dataset.off : blocked() ? toggle.dataset.blocked : toggle.dataset.on;
    toggle.classList.toggle("text-amber-300", blocked());
    toggle.classList.toggle("text-white/70", !blocked());
    toggle.setAttribute("aria-pressed", enabled() ? "true" : "false");
  }

  document.addEventListener("click", (e) => {
    if (!e.target.closest("#sound-toggle")) return;
    // While blocked, the click only allows the sound instead of turning it off.
    if (!unlocking) setEnabled(!enabled());
    updateToggle();
    if (enabled()) sounds.hit();
    else cancelSpeech();
  });

  window.addEventListener("storage", e => {
    if (e.key === storageKey || e.key === "darts-o-mat-caller" || e.key === null) {
      muted = undefined;
      cancelSpeech();
      updateToggle();
    }
  });
  window.addEventListener("pagehide", resetBoard);
  document.addEventListener("visibilitychange", () => {
    resetBoard();
    if (!document.hidden) checkBoard();
  });
  document.addEventListener("htmx:sseError", resetBoard);
  document.addEventListener("htmx:sseOpen", e => {
    if (e.target.dataset.opened) resetBoard();
  });

  // Any interaction allows audio, not only clicks. It comes before the click, so
  // unlocking remembers whether audio was blocked when the toggle was pressed.
  for (const type of ["pointerdown", "keydown"]) {
    document.addEventListener(type, () => {
      unlocking = blocked();
      if (enabled()) audio();
    });
  }

  // htmx:load fires for the page and for everything htmx swaps in (darts, SSE pushes).
  document.addEventListener("htmx:load", () => {
    if (document.getElementById("board") && enabled()) audio(); // tells whether audio is blocked
    checkBoard();
    updateToggle();
  });
})();
