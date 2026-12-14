import { onBeforeUnmount, ref } from 'vue';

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
    network: 'Speech recognition needs a network connection.',
};

/**
 * useSpeech turns one spoken sentence into text with the browser's own speech
 * recognition (Chrome, Edge, Safari). While the visitor talks, `heard` holds
 * the words so far, which onWords also gets; when they stop, onResult gets the
 * whole sentence.
 */
export function useSpeech(onResult: (text: string) => void, onWords?: (text: string) => void) {
    const Recognition = typeof window === 'undefined' ? undefined : (window.SpeechRecognition ?? window.webkitSpeechRecognition);
    const supported = Recognition !== undefined;

    const listening = ref(false);
    const heard = ref('');
    const error = ref('');

    let recognizer: Recognizer | undefined;

    function start() {
        if (!Recognition || listening.value) return;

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
            if (final) onResult(text.trim());
            else onWords?.(text.trim());
        };
        recognizer.onerror = (event) => {
            if (event.error !== 'aborted') error.value = errors[event.error] ?? `Speech recognition failed (${event.error}).`;
        };
        recognizer.onend = () => (listening.value = false);

        heard.value = '';
        error.value = '';
        listening.value = true;
        recognizer.start();
    }

    function stop() {
        recognizer?.stop();
    }

    function toggle() {
        if (listening.value) stop();
        else start();
    }

    onBeforeUnmount(() => recognizer?.abort());

    return { supported, listening, heard, error, start, stop, toggle };
}
