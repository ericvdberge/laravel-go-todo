import { onBeforeUnmount, ref, watch } from 'vue';

import { microphones as listMicrophones, record, type Microphone, type Recording } from '@/composables/useRecorder';

// The Web Speech API's recognizer. TypeScript's DOM types describe its results
// but not the recognizer itself, which Chrome and Safari still prefix.
interface Recognizer extends EventTarget {
    lang: string;
    interimResults: boolean;
    continuous: boolean;
    start(): void;
    stop(): void;
    abort(): void;
    onresult: ((event: { resultIndex: number; results: SpeechRecognitionResultList }) => void) | null;
    onerror: ((event: { error: string }) => void) | null;
    onend: (() => void) | null;
    onaudiostart: (() => void) | null;
}
type RecognizerClass = new () => Recognizer;

declare global {
    interface Window {
        SpeechRecognition?: RecognizerClass;
        webkitSpeechRecognition?: RecognizerClass;
    }
}

const errors: Record<string, string> = {
    'not-allowed': 'Microphone access was blocked. Allow it in the address bar to talk to your todos.',
    'service-not-allowed': 'Speech recognition is turned off in this browser.',
    'no-speech': 'Didn’t catch that. Tap the mic and try again.',
    'audio-capture': 'No microphone found.',
    server: 'Speech recognition failed. Type your todo instead.',
};

// The browser's recognizer fails with these when it can't use its online
// speech service: Chromium, Brave and Opera have the recognizer but no access
// to Google's, and a firewall can block it for Chrome too.
const unavailable = ['network', 'service-not-allowed', 'language-not-supported'];
const RECORD = 'speech.record';
const MICROPHONE = 'speech.microphone';

/**
 * useSpeech turns one spoken sentence into text. It uses the browser's own
 * speech recognition where that works (Chrome, Edge, Safari): while the
 * visitor talks, `heard` holds the words so far, which onWords also gets.
 * Elsewhere it records the sentence and has the server's speech model
 * transcribe it; it switches to that by itself, for good, the first time the
 * browser's recognition can't reach its service. When the visitor stops
 * talking, onResult gets the whole sentence, and for a recording also when
 * the talking stopped.
 */
export function useSpeech(onResult: (text: string, endedAt?: number) => void, onWords?: (text: string) => void) {
    const Recognition = typeof window === 'undefined' ? undefined : (window.SpeechRecognition ?? window.webkitSpeechRecognition);
    const canRecord = typeof window !== 'undefined' && !!navigator.mediaDevices?.getUserMedia && typeof MediaRecorder !== 'undefined';
    const supported = Recognition !== undefined || canRecord;
    let recordInstead = !Recognition || (canRecord && localStorage.getItem(RECORD) === '1');

    const listening = ref(false);
    // starting is true while the microphone opens, before it records.
    const starting = ref(false);
    // transcribing is true while the server turns a recording into text.
    const transcribing = ref(false);
    // heardBy says what recognized the last sentence: the browser itself, or
    // the server's speech model, from the recording at recordingUrl.
    const heardBy = ref<'browser' | 'server'>(recordInstead ? 'server' : 'browser');
    const recordingUrl = ref('');
    // records is true where sentences are recorded rather than recognized
    // by the browser: only then can the visitor choose the microphone.
    const records = ref(recordInstead);
    const microphones = ref<Microphone[]>([]);
    const microphone = ref((canRecord && localStorage.getItem(MICROPHONE)) || '');
    watch(microphone, (id) => (id ? localStorage.setItem(MICROPHONE, id) : localStorage.removeItem(MICROPHONE)));

    async function findMicrophones() {
        microphones.value = await listMicrophones().catch(() => []);
    }
    if (canRecord) {
        void findMicrophones();
        navigator.mediaDevices.addEventListener('devicechange', findMicrophones);
        onBeforeUnmount(() => navigator.mediaDevices.removeEventListener('devicechange', findMicrophones));
    }
    const heard = ref('');
    const error = ref('');

    let recognizer: Recognizer | undefined;
    let recording: Recording | undefined;
    let switching = false;

    function start() {
        if (listening.value || starting.value || transcribing.value) return;
        heard.value = '';
        error.value = '';
        if (recordInstead) void startRecording();
        else startRecognizer();
    }

    function startRecognizer() {
        if (!Recognition) return;

        recognizer = new Recognition();
        recognizer.lang = navigator.language || 'en-US';
        recognizer.interimResults = true;
        recognizer.continuous = false;

        recognizer.onresult = (event) => {
            let text = '';
            let final = false;
            for (let i = 0; i < event.results.length; i++) {
                text += event.results[i][0].transcript;
                final = event.results[i].isFinal;
            }
            heard.value = text;
            if (!text.trim()) return;
            if (final) {
                heardBy.value = 'browser';
                onResult(text.trim());
            } else onWords?.(text.trim());
        };
        recognizer.onerror = (event) => {
            if (event.error === 'aborted') return;
            if (unavailable.includes(event.error) && canRecord) {
                switching = true; // onend starts recording
                return;
            }
            error.value = errors[event.error] ?? `Speech recognition failed (${event.error}).`;
        };
        // Some browsers have a recognizer that never starts, without an error
        // (headless Chromium): with the microphone allowed, it should be
        // listening within moments.
        const silent = recognizer;
        const watchdog = setTimeout(async () => {
            const mic = await navigator.permissions?.query({ name: 'microphone' as PermissionName }).catch(() => undefined);
            if (mic?.state !== 'granted' || recognizer !== silent || !listening.value) return;
            silent.onresult = silent.onerror = silent.onend = silent.onaudiostart = null;
            silent.abort();
            recordFromNowOn();
        }, 3000);
        recognizer.onaudiostart = () => clearTimeout(watchdog);
        recognizer.onend = () => {
            clearTimeout(watchdog);
            listening.value = false;
            if (switching) {
                switching = false;
                recordFromNowOn();
            }
        };

        listening.value = true;
        recognizer.start();
    }

    // recordFromNowOn records instead of using the browser's recognition, now
    // and on later visits.
    function recordFromNowOn() {
        recordInstead = records.value = true;
        localStorage.setItem(RECORD, '1');
        void startRecording();
    }

    async function startRecording() {
        starting.value = true;
        try {
            recording = await record(
                {
                    onEnd: (audio) => {
                        listening.value = false;
                        transcribing.value = true;
                        if (recordingUrl.value) URL.revokeObjectURL(recordingUrl.value);
                        recordingUrl.value = URL.createObjectURL(audio);
                    },
                    onText: (text, endedAt) => {
                        transcribing.value = false;
                        heard.value = text;
                        heardBy.value = 'server';
                        onResult(text, endedAt);
                    },
                    onError: (code, message) => {
                        transcribing.value = false;
                        error.value = message ?? errors[code] ?? `Speech recognition failed (${code}).`;
                    },
                },
                microphone.value,
            );
            void findMicrophones(); // their names are known now
            listening.value = true;
        } catch (e) {
            const denied = e instanceof DOMException && (e.name === 'NotAllowedError' || e.name === 'SecurityError');
            error.value = denied ? errors['not-allowed'] : errors['audio-capture'];
        } finally {
            starting.value = false;
        }
    }

    function stop() {
        recognizer?.stop();
        recording?.stop();
    }

    function toggle() {
        if (listening.value) stop();
        else start();
    }

    onBeforeUnmount(() => {
        recognizer?.abort();
        recording?.abort();
        if (recordingUrl.value) URL.revokeObjectURL(recordingUrl.value);
    });

    return {
        supported,
        listening,
        starting,
        transcribing,
        heard,
        heardBy,
        recordingUrl,
        records,
        microphones,
        microphone,
        error,
        start,
        stop,
        toggle,
    };
}
