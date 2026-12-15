import { cookie } from '@/lib/cookie';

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

/**
 * record records one spoken sentence with the microphone, ends it when the
 * speaker goes quiet, and has the server's speech model transcribe it. The
 * todo pages use it where the browser's own speech recognition is missing
 * (Firefox) or can't reach its online service (Chromium, Brave).
 */
export async function record(events: RecordingEvents, microphone = ''): Promise<Recording> {
    const stream = await open(microphone);
    const mimeType = ['audio/webm;codecs=opus', 'audio/webm', 'audio/mp4', 'audio/ogg;codecs=opus'].find((type) =>
        MediaRecorder.isTypeSupported(type),
    );
    const recorder = new MediaRecorder(stream, mimeType ? { mimeType } : undefined);
    const chunks: Blob[] = [];
    recorder.ondataavailable = (event) => chunks.push(event.data);

    // Listen to how loud it is, to hear when the speaker starts and stops.
    const audio = new AudioContext();
    const analyser = audio.createAnalyser();
    analyser.fftSize = 1024;
    audio.createMediaStreamSource(stream).connect(analyser);
    const samples = new Float32Array(analyser.fftSize);

    // Only now is the microphone recording, which can take a moment (more
    // with a headset or a dock): the caller says "Listening…" once this
    // returns, so nobody starts talking before it records.
    await new Promise<void>((resolve) => {
        recorder.onstart = () => resolve();
        recorder.start();
    });

    const started = performance.now();
    // floor is the room's own noise: the quietest it has been. (Not an
    // average of the first moments: someone may be talking already.)
    let floor = Infinity;
    let spoke = 0; // how long someone has talked, in ms
    let lastVoice = 0;
    let endedAt = 0; // when the talking stopped
    let stoppedAt = 0; // when the recording did, a moment later
    let transcribe = true;

    const timer = setInterval(() => {
        analyser.getFloatTimeDomainData(samples);
        let sum = 0;
        for (const s of samples) sum += s * s;
        const level = Math.sqrt(sum / samples.length);
        const now = performance.now();

        if (level > 1e-4) floor = Math.min(floor, level); // a microphone's first samples can be all zeros
        if (now - started < 150) return;
        if (level > Math.max(floor === Infinity ? 0 : floor * 3, 0.01)) {
            spoke += 50;
            lastVoice = now;
        }
        const talked = spoke >= 150;
        if ((talked && now - lastVoice > QUIET_MS) || (!talked && now - started > WAIT_MS) || now - started > MAX_MS) {
            end(talked ? lastVoice : now);
        }
    }, 50);

    function end(at: number) {
        if (recorder.state === 'inactive') return;
        endedAt = at;
        stoppedAt = performance.now();
        clearInterval(timer);
        recorder.stop();
        stream.getTracks().forEach((track) => track.stop());
        void audio.close();
    }

    recorder.onstop = async () => {
        if (!transcribe) return;
        const recorded = new Blob(chunks, { type: recorder.mimeType });
        events.onEnd(recorded);
        if (spoke < 150) return events.onError('no-speech');

        const body = new FormData();
        body.append('audio', recorded, recorder.mimeType.includes('mp4') ? 'command.mp4' : 'command.webm');
        body.append('language', navigator.language || '');
        // The whole recording's length: the speech model reads only that much.
        body.append('seconds', ((stoppedAt - started) / 1000 + 0.2).toFixed(1));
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
    };

    return {
        stop: () => end(performance.now()),
        abort: () => {
            transcribe = false;
            end(performance.now());
        },
    };
}

/**
 * open opens the microphone with this device id, or the system's default one.
 * Noise suppression and automatic gain stay on, so a quiet microphone is still
 * heard, but echo cancellation is off: it is for calls, and nothing plays here
 * to echo, while it can make speech sound worse.
 */
async function open(microphone: string): Promise<MediaStream> {
    const audio: MediaTrackConstraints = { channelCount: 1, echoCancellation: false, noiseSuppression: true, autoGainControl: true };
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
