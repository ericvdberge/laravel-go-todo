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
    // onEnd is called when the recording ends, before it is transcribed.
    onEnd(): void;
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
export async function record(events: RecordingEvents): Promise<Recording> {
    const stream = await navigator.mediaDevices.getUserMedia({
        audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true },
    });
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

    const started = performance.now();
    let floor = 0; // the room's own noise, measured in the first moments
    let floors = 0;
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

        if (now - started < 250) {
            floor = (floor * floors + level) / ++floors;
            return;
        }
        if (level > Math.max(floor * 3, 0.01)) {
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
        events.onEnd();
    }

    recorder.onstop = async () => {
        if (!transcribe) return;
        if (spoke < 150) return events.onError('no-speech');

        const body = new FormData();
        body.append('audio', new Blob(chunks, { type: recorder.mimeType }), recorder.mimeType.includes('mp4') ? 'command.mp4' : 'command.webm');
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

    recorder.start();

    return {
        stop: () => end(performance.now()),
        abort: () => {
            transcribe = false;
            end(performance.now());
        },
    };
}
