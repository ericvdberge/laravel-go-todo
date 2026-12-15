// Whisper's input: 16 kHz, mono, 16-bit PCM.
export const WAV_RATE = 16000;

/**
 * toWav turns raw microphone samples into a WAV file at 16 kHz: the format
 * Whisper reads, uncompressed, so nothing is lost on the way. It removes any
 * DC offset and brings a quiet recording up to a clear level (at most 10
 * times louder, so a silent one doesn't turn into loud hiss).
 */
export function toWav(chunks: Float32Array[], rate: number): Blob {
    const samples = resample(concat(chunks), rate, WAV_RATE);

    let mean = 0;
    for (const s of samples) mean += s;
    mean /= samples.length || 1;
    let peak = 0;
    for (let i = 0; i < samples.length; i++) {
        samples[i] -= mean;
        peak = Math.max(peak, Math.abs(samples[i]));
    }
    const gain = peak > 0 ? Math.min(0.9 / peak, 10) : 1;

    const data = new DataView(new ArrayBuffer(44 + samples.length * 2));
    const text = (at: number, s: string) => [...s].forEach((c, i) => data.setUint8(at + i, c.charCodeAt(0)));
    text(0, 'RIFF');
    data.setUint32(4, 36 + samples.length * 2, true);
    text(8, 'WAVE');
    text(12, 'fmt ');
    data.setUint32(16, 16, true); // size of the format chunk
    data.setUint16(20, 1, true); // PCM
    data.setUint16(22, 1, true); // mono
    data.setUint32(24, WAV_RATE, true);
    data.setUint32(28, WAV_RATE * 2, true); // bytes a second
    data.setUint16(32, 2, true); // bytes a sample
    data.setUint16(34, 16, true); // bits a sample
    text(36, 'data');
    data.setUint32(40, samples.length * 2, true);
    for (let i = 0; i < samples.length; i++) {
        const s = Math.max(-1, Math.min(1, samples[i] * gain));
        data.setInt16(44 + i * 2, s < 0 ? s * 0x8000 : s * 0x7fff, true);
    }

    return new Blob([data.buffer], { type: 'audio/wav' });
}

function concat(chunks: Float32Array[]): Float32Array {
    const all = new Float32Array(chunks.reduce((n, c) => n + c.length, 0));
    let at = 0;
    for (const c of chunks) {
        all.set(c, at);
        at += c.length;
    }

    return all;
}

// resample changes the sample rate with a windowed-sinc filter: each new
// sample is a weighted sum of the old ones around it, which also removes the
// sounds too high for the new rate (they would come back as distortion).
export function resample(samples: Float32Array, from: number, to: number): Float32Array {
    if (from === to) return samples;
    const step = from / to;
    // Cut off a little below half the lower rate (7.2 kHz for 16 kHz).
    const cutoff = (0.45 * Math.min(from, to)) / from; // in cycles a source sample
    const reach = Math.ceil(16 / (2 * cutoff)); // 16 zero crossings each side
    const out = new Float32Array(Math.floor(samples.length / step));
    for (let i = 0; i < out.length; i++) {
        const center = i * step;
        const first = Math.max(0, Math.ceil(center - reach));
        const last = Math.min(samples.length - 1, Math.floor(center + reach));
        let sum = 0;
        let weights = 0;
        for (let j = first; j <= last; j++) {
            const d = j - center;
            const x = 2 * cutoff * d;
            const sinc = x === 0 ? 1 : Math.sin(Math.PI * x) / (Math.PI * x);
            const window = 0.42 + 0.5 * Math.cos((Math.PI * d) / reach) + 0.08 * Math.cos((2 * Math.PI * d) / reach); // Blackman
            const w = sinc * window;
            sum += samples[j] * w;
            weights += w;
        }
        out[i] = weights ? sum / weights : 0;
    }

    return out;
}
