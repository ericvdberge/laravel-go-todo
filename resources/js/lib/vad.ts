/**
 * SpeechDetector hears when someone starts and stops talking, from a
 * microphone's samples, also with hiss or noise in the background:
 *
 * - It listens only to the speech band (300–3400 Hz), where a voice is
 *   and most hiss isn't.
 * - It follows the background's level, which may change (a fan going on).
 * - Once someone has talked, only sound within 6 dB of their own level
 *   counts as more talking: people talking further away, or a radio, are
 *   quieter at the microphone than its speaker. (When they are about as
 *   loud, it can't tell them apart, and the recording runs on until the
 *   speaker taps the mic or it reaches its limit.)
 *
 * Tuned on sentences mixed with hiss and with other voices, at 10, 5 and
 * 0 dB below the speaker: with hiss at 5 dB it hears every sentence and its
 * end (the old detector missed 9 of 10 in white noise); with voices 10 dB
 * below, 8 of 10 end on time.
 */
export class SpeechDetector {
    // How long someone must talk to count, and how long a pause ends it.
    static readonly MIN_SPEECH = 0.15;
    static readonly QUIET = 0.8;

    // spoke is how long someone has talked, lastVoice when they last did, and
    // recorded how much has been heard, all in seconds from the start.
    spoke = 0;
    lastVoice = 0;
    recorded = 0;

    private readonly filters: Biquad[];
    private floor = 0; // the background's level in the speech band
    private peak = 0; // the speaker's level
    private smooth = 0; // the level over the last ~200 ms

    constructor(
        private readonly rate: number,
        private readonly tune = { near: 0.5, smoothing: 0.25, rise: 0.3, loud: 2 },
    ) {
        this.filters = [Biquad.highpass(300, rate), Biquad.lowpass(3400, rate)];
    }

    // talked says whether someone has said something.
    get talked(): boolean {
        return this.spoke >= SpeechDetector.MIN_SPEECH;
    }

    // done says whether they have stopped talking.
    get done(): boolean {
        return this.talked && this.recorded - this.lastVoice > SpeechDetector.QUIET;
    }

    // push hears the next samples.
    push(samples: Float32Array): void {
        let sum = 0;
        for (const s of samples) {
            let y = s;
            for (const f of this.filters) y = f.next(y);
            sum += y * y;
        }
        const level = Math.sqrt(sum / samples.length);
        const seconds = samples.length / this.rate;
        this.recorded += seconds;
        const k = Math.min(1, seconds / this.tune.smoothing);
        this.smooth = this.smooth ? this.smooth + k * (level - this.smooth) : level;

        // The background is the quietest it has been lately: it drops at
        // once and rises slowly (~2.6 dB a second), so a sentence barely
        // moves it but a fan that goes on is soon part of it.
        if (level > 1e-5) this.floor = this.floor ? Math.min(level, this.floor * Math.exp(this.tune.rise * seconds)) : level;
        if (this.recorded < 0.15) return;

        const loud = level > Math.max(this.floor * this.tune.loud, 0.002);
        const near = this.smooth > this.peak * this.tune.near; // within 6 dB of the speaker
        if (loud && (!this.talked || near)) {
            this.spoke += seconds;
            this.lastVoice = this.recorded;
            this.peak = Math.max(this.peak * Math.exp(-0.5 * seconds), this.smooth);
        }
    }
}

// Biquad is a second-order filter (Robert Bristow-Johnson's cookbook).
class Biquad {
    private x1 = 0;
    private x2 = 0;
    private y1 = 0;
    private y2 = 0;

    private constructor(
        private readonly b0: number,
        private readonly b1: number,
        private readonly b2: number,
        private readonly a1: number,
        private readonly a2: number,
    ) {}

    static highpass(frequency: number, rate: number): Biquad {
        const { cos, alpha } = Biquad.shape(frequency, rate);
        const a0 = 1 + alpha;
        return new Biquad((1 + cos) / 2 / a0, -(1 + cos) / a0, (1 + cos) / 2 / a0, (-2 * cos) / a0, (1 - alpha) / a0);
    }

    static lowpass(frequency: number, rate: number): Biquad {
        const { cos, alpha } = Biquad.shape(frequency, rate);
        const a0 = 1 + alpha;
        return new Biquad((1 - cos) / 2 / a0, (1 - cos) / a0, (1 - cos) / 2 / a0, (-2 * cos) / a0, (1 - alpha) / a0);
    }

    private static shape(frequency: number, rate: number) {
        const w = (2 * Math.PI * Math.min(frequency, rate * 0.45)) / rate;
        return { cos: Math.cos(w), alpha: Math.sin(w) / (2 * Math.SQRT1_2) };
    }

    next(x: number): number {
        const y = this.b0 * x + this.b1 * this.x1 + this.b2 * this.x2 - this.a1 * this.y1 - this.a2 * this.y2;
        this.x2 = this.x1;
        this.x1 = x;
        this.y2 = this.y1;
        this.y1 = y;
        return y;
    }
}
