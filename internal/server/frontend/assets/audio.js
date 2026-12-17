import { createSynthesizer } from "./synthesizer.js";

export const decodedCacheLimit = 32 * 1024 * 1024;
const encodedClipLimit = 20 * 1024 * 1024;
const bufferBytes = buffer => buffer.length * buffer.numberOfChannels * 4;

export class ClipCache {
  constructor(context, fetcher = fetch, limit = decodedCacheLimit) {
    this.context = context;
    this.fetcher = fetcher;
    this.limit = limit;
    this.bytes = 0;
    this.entries = new Map();
  }

  async get(url, signal) {
    if (this.entries.has(url)) {
      const buffer = this.entries.get(url);
      this.entries.delete(url);
      this.entries.set(url, buffer);
      return buffer;
    }
    const response = await this.fetcher(url, { signal, credentials: "same-origin" });
    if (!response.ok || Number(response.headers.get("content-length")) > encodedClipLimit) {
      throw new Error("Caller recording unavailable");
    }
    const reader = response.body.getReader();
    const chunks = [];
    let length = 0;
    try {
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        length += value.byteLength;
        if (length > encodedClipLimit) throw new Error("Caller recording too large");
        chunks.push(value);
      }
    } finally {
      await reader.cancel();
    }
    const encoded = new Uint8Array(length);
    let offset = 0;
    for (const chunk of chunks) {
      encoded.set(chunk, offset);
      offset += chunk.byteLength;
    }
    const buffer = await this.context.decodeAudioData(encoded.buffer);
    const size = bufferBytes(buffer);
    if (size > this.limit) throw new Error("Decoded caller recording too large");
    if (signal?.aborted) throw new DOMException("Cancelled", "AbortError");
    while (this.bytes + size > this.limit) {
      const oldest = this.entries.keys().next().value;
      this.bytes -= bufferBytes(this.entries.get(oldest));
      this.entries.delete(oldest);
    }
    this.entries.set(url, buffer);
    this.bytes += size;
    return buffer;
  }
}

// No AudioContext or requests exist before an explicit interaction. Owners decide
// whether a live fact is still eligible; this layer never stores an autoplay queue.
export class AudioPlayer {
  constructor(options = {}) {
    this.contextFactory = options.contextFactory ?? (() => {
      const Context = globalThis.AudioContext ?? globalThis.webkitAudioContext;
      if (!Context) throw new Error("Web Audio unavailable");
      return new Context();
    });
    this.fetcher = options.fetcher ?? ((...request) => globalThis.fetch(...request));
    this.context = null;
    this.generation = 0;
    this.controller = new AbortController();
    this.sources = new Map();
    this.effectsVolume = 50;
    this.callerVolume = 50;
    this.muted = false;
    this.speaking = false;
  }

  get ready() { return this.context?.state === "running"; }

  async unlock() {
    if (!this.context) {
      this.context = this.contextFactory();
      const limiter = this.context.createDynamicsCompressor();
      limiter.threshold.value = -8;
      limiter.knee.value = 6;
      limiter.ratio.value = 12;
      limiter.attack.value = 0.002;
      limiter.release.value = 0.1;
      limiter.connect(this.context.destination);
      this.callerGain = this.context.createGain();
      this.effectsGain = this.context.createGain();
      this.callerGain.connect(limiter);
      this.effectsGain.connect(limiter);
      this.synth = createSynthesizer(this.context, this.effectsGain);
      this.cache = new ClipCache(this.context, this.fetcher);
      this.mix();
    }
    if (this.context.state === "suspended") await this.context.resume();
    if (!this.ready) throw new Error("Audio blocked");
  }

  setVolumes(caller, effects, muted = false) {
    this.callerVolume = caller;
    this.effectsVolume = effects;
    this.muted = muted;
    this.mix();
  }

  mix() {
    if (!this.context) return;
    this.callerGain.gain.value = this.muted ? 0 : this.callerVolume / 100;
    this.effectsGain.gain.value = this.muted ? 0 :
      5 * this.effectsVolume / 100 * (this.speaking ? 0.25 : 1);
  }

  playEffect(cue, style) {
    if (this.ready && !this.muted) this.synth.play(cue, style);
  }

  async playCaller(bundle, cues, stillEligible = () => true) {
    if (!this.ready || this.muted) return;
    const generation = this.generation;
    const signal = this.controller.signal;
    const valid = () => generation === this.generation && !signal.aborted &&
      this.ready && !this.muted && stillEligible();
    let started = false;
    try {
      for (const cue of cues) {
        const tokens = bundle.cues[cue];
        if (!tokens) throw new Error("Unknown caller cue");
        for (const token of tokens) {
          if (!valid()) return;
          const buffer = await this.cache.get(bundle.tokens[token], signal);
          if (!valid()) return;
          // Eligibility includes queue age only until the utterance starts.
          if (!started) {
            started = true;
            stillEligible = () => true;
          }
          this.speaking = true;
          this.mix();
          await new Promise(resolve => {
            const source = this.context.createBufferSource();
            source.buffer = buffer;
            source.connect(this.callerGain);
            const finish = () => {
              this.sources.delete(source);
              resolve();
            };
            this.sources.set(source, finish);
            source.onended = finish;
            source.start();
          });
        }
      }
    } finally {
      if (generation === this.generation) {
        this.speaking = false;
        this.mix();
      }
    }
  }

  cancel() {
    this.generation++;
    this.controller.abort();
    this.controller = new AbortController();
    for (const [source, finish] of this.sources) {
      try { source.stop(); } catch { /* Already ended. */ }
      finish();
    }
    this.sources.clear();
    this.synth?.stop();
    this.speaking = false;
    this.mix();
  }
}
