import { cookie } from '@/lib/cookie';
import { toWav } from '@/lib/wav';

// Recording ends after this much quiet once someone has started talking.
const QUIET_MS = 800;
// Or when nobody says anything for this long, or after this long in all.
const WAIT_MS = 8000;
const MAX_MS = 20000;

export interface Recording {
    // stop ends the recording now and transcribes it.
    stop(): void;
    // abort ends it without transcribing.
    abort(): void;
}

export interface RecordingEvents {
    // onEnd is called when the recording ends, before it is transcribed,
    // with what was recorded.
    onEnd(audio: Blob): void;
    // onText gets what was said, and when the talking stopped.
    onText(text: string, endedAt: number): void;
    onError(code: string, message?: string): void;
}

// capture runs in the audio thread and hands the microphone's samples over
// as they come, in pieces of about 40 ms.
const capture = `
registerProcessor('capture', class extends AudioWorkletProcessor {
    constructor() { super(); this.buffer = []; this.size = 0; }
    process(inputs) {
        const samples = inputs[0] && inputs[0][0];
        if (samples) {
            this.buffer.push(samples.slice(0));
            this.size += samples.length;
            if (this.size >= 2048) {
                const piece = new Float32Array(this.size);
                let at = 0;
                for (const b of this.buffer) { piece.set(b, at); at += b.length; }
                this.port.postMessage(piece, [piece.buffer]);
                this.buffer = []; this.size = 0;
            }
        }
        return true;
    }
});`;

/**
 * record records one spoken sentence with the microphone, ends it when the
 * speaker goes quiet, and has the server's speech model transcribe it. The
 * todo pages use it where the browser's own speech recognition is missing
 * (Firefox) or can't reach its online service (Chromium, Brave).
 *
 * It records the microphone's own samples, without the browser's processing
 * for calls, and sends them uncompressed, as Whisper's 16 kHz WAV (see
 * lib/wav.ts).
 */
export async function record(events: RecordingEvents, microphone = ''): Promise<Recording> {
    const stream = await open(microphone);
    const audio = new AudioContext();
    const module = URL.createObjectURL(new Blob([capture], { type: 'application/javascript' }));
    await audio.audioWorklet.addModule(module);
    URL.revokeObjectURL(module);
    const node = new AudioWorkletNode(audio, 'capture');
    // The node has to be connected to the speakers to run; nothing reaches them.
    const mute = audio.createGain();
    mute.gain.value = 0;
    audio.createMediaStreamSource(stream).connect(node).connect(mute).connect(audio.destination);
    await audio.resume();

    const chunks: Float32Array[] = [];
    let recorded = 0; // ms
    // floor is the room's own noise: the quietest it has been. (Not an
    // average of the first moments: someone may be talking already.)
    let floor = Infinity;
    let spoke = 0; // how long someone has talked, in ms
    let lastVoice = 0;
    let endedAt = 0; // when the talking stopped
    let done = false;
    let transcribe = true;

    // Only once samples arrive is the microphone recording, which can take
    // a moment (more with a headset or a dock): the caller says "Listening…"
    // once this returns, so nobody starts talking before it records.
    await new Promise<void>((resolve, reject) => {
        const silent = setTimeout(() => {
            stream.getTracks().forEach((track) => track.stop());
            void audio.close();
            reject(new DOMException('The microphone sends no sound.', 'NotReadableError'));
        }, 5000);
        node.port.onmessage = ({ data }: MessageEvent<Float32Array>) => {
            clearTimeout(silent);
            resolve();
            if (done) return;
            chunks.push(data);
            recorded += (data.length / audio.sampleRate) * 1000;

            let sum = 0;
            for (const s of data) sum += s * s;
            const level = Math.sqrt(sum / data.length);
            const now = performance.now();
            if (level > 1e-4) floor = Math.min(floor, level); // a microphone's first samples can be all zeros
            if (recorded < 150) return;
            if (level > Math.max(floor === Infinity ? 0 : floor * 3, 0.01)) {
                spoke += (data.length / audio.sampleRate) * 1000;
                lastVoice = now;
            }
            const talked = spoke >= 150;
            if ((talked && now - lastVoice > QUIET_MS) || (!talked && recorded > WAIT_MS) || recorded > MAX_MS) {
                end(talked ? lastVoice : now);
            }
        };
    });

    function end(at: number) {
        if (done) return;
        done = true;
        endedAt = at;
        node.port.onmessage = null;
        stream.getTracks().forEach((track) => track.stop());
        void audio.close();
        if (transcribe) void send();
    }

    async function send() {
        const wav = toWav(chunks, audio.sampleRate);
        events.onEnd(wav);
        if (spoke < 150) return events.onError('no-speech');

        const body = new FormData();
        body.append('audio', wav, 'command.wav');
        body.append('language', navigator.language || '');
        // The whole recording's length: the speech model reads only that much.
        body.append('seconds', (recorded / 1000 + 0.2).toFixed(1));
        try {
            const res = await fetch('/voice/transcriptions', {
                method: 'POST',
                headers: { Accept: 'application/json', 'X-XSRF-TOKEN': cookie('XSRF-TOKEN') },
                body,
            });
            const json = (await res.json()) as { text?: string; error?: string; message?: string };
            if (!res.ok) return events.onError('server', json.error ?? json.message);
            if (!json.text) return events.onError('no-speech');
            events.onText(json.text, endedAt);
        } catch {
            events.onError('server', 'Couldn’t reach the server to transcribe that.');
        }
    }

    return {
        stop: () => end(performance.now()),
        abort: () => {
            transcribe = false;
            end(performance.now());
        },
    };
}

/**
 * open opens the microphone with this device id, or the system's default one,
 * without the browser's processing for calls: echo cancellation, noise
 * suppression and automatic gain make speech sound muffled or distorted, and
 * Chrome's automatic gain even turns the system's microphone volume up and
 * down as someone talks. Whisper copes with noise better on its own, and
 * toWav brings a quiet recording up to a clear level.
 */
async function open(microphone: string): Promise<MediaStream> {
    const audio: MediaTrackConstraints = { channelCount: 1, echoCancellation: false, noiseSuppression: false, autoGainControl: false };
    if (!microphone) return navigator.mediaDevices.getUserMedia({ audio });
    try {
        return await navigator.mediaDevices.getUserMedia({ audio: { ...audio, deviceId: { exact: microphone } } });
    } catch (e) {
        // The chosen microphone is gone, e.g. a headset that was unplugged.
        if (e instanceof DOMException && (e.name === 'OverconstrainedError' || e.name === 'NotFoundError')) {
            return navigator.mediaDevices.getUserMedia({ audio });
        }
        throw e;
    }
}

export interface Microphone {
    id: string;
    label: string;
}

// microphones lists the microphones the browser can record from. Their names
// are only known once the visitor has allowed the microphone.
export async function microphones(): Promise<Microphone[]> {
    const devices = await navigator.mediaDevices.enumerateDevices();

    return devices
        .filter((d) => d.kind === 'audioinput' && d.deviceId && d.deviceId !== 'default' && d.deviceId !== 'communications')
        .map((d, i) => ({ id: d.deviceId, label: d.label || `Microphone ${i + 1}` }));
}
