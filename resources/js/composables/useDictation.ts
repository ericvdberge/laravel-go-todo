import { onBeforeUnmount, ref, watch } from 'vue';

import { toWav } from '@/lib/wav';

export type DictationLanguage = 'nl' | 'en' | 'auto';
type DictationState = 'idle' | 'recording' | 'transcribing';

// A todo is a sentence, not a speech: stop by ourselves after this long.
const MAX_SECONDS = 30;
const LANGUAGE_KEY = 'dictation-language';

function startingLanguage(): DictationLanguage {
    const saved = localStorage.getItem(LANGUAGE_KEY);
    if (saved === 'nl' || saved === 'en' || saved === 'auto') return saved;

    return navigator.language.toLowerCase().startsWith('nl') ? 'nl' : 'en';
}

// useDictation records from the microphone, sends the clip to POST
// /transcriptions (the `transcription` container) and hands the text to onText.
// Click once to start, again to stop.
export function useDictation(onText: (text: string) => void) {
    const state = ref<DictationState>('idle');
    const error = ref('');
    const language = ref<DictationLanguage>(startingLanguage());
    const supported = typeof MediaRecorder !== 'undefined' && !!navigator.mediaDevices?.getUserMedia;

    watch(language, (value) => localStorage.setItem(LANGUAGE_KEY, value));

    let recorder: MediaRecorder | null = null;
    let timeout: ReturnType<typeof setTimeout> | undefined;

    async function start() {
        error.value = '';
        let stream: MediaStream;
        try {
            stream = await navigator.mediaDevices.getUserMedia({ audio: true });
        } catch {
            error.value = 'Allow the microphone to dictate a todo.';
            return;
        }

        const chunks: Blob[] = [];
        recorder = new MediaRecorder(stream);
        recorder.ondataavailable = (event) => chunks.push(event.data);
        recorder.onstop = () => {
            stream.getTracks().forEach((track) => track.stop());
            clearTimeout(timeout);
            recorder = null;
            void transcribe(new Blob(chunks, { type: chunks[0]?.type }));
        };
        recorder.start();
        state.value = 'recording';
        timeout = setTimeout(stop, MAX_SECONDS * 1000);
    }

    function stop() {
        if (recorder?.state === 'recording') recorder.stop();
    }

    async function transcribe(recording: Blob) {
        state.value = 'transcribing';
        try {
            const body = new FormData();
            body.append('audio', await toWav(recording), 'dictation.wav');
            body.append('language', language.value);

            const response = await fetch('/transcriptions', {
                method: 'POST',
                body,
                headers: { Accept: 'application/json', 'X-XSRF-TOKEN': xsrfToken() },
            });
            if (response.status === 503) {
                error.value = 'Transcription is still starting up. Try again in a minute.';
                return;
            }
            if (!response.ok) {
                error.value = 'Could not transcribe that. Try again.';
                return;
            }

            const { text } = (await response.json()) as { text: string };
            if (text) {
                onText(text);
            } else {
                error.value = "Didn't catch that. Try again.";
            }
        } catch {
            error.value = 'Could not transcribe that. Try again.';
        } finally {
            state.value = 'idle';
        }
    }

    function toggle() {
        if (state.value === 'recording') stop();
        else if (state.value === 'idle') void start();
    }

    onBeforeUnmount(stop);

    return { state, error, language, supported, toggle };
}

// The CSRF middleware sets an XSRF-TOKEN cookie; fetch doesn't send it back
// by itself as Inertia's client does.
function xsrfToken(): string {
    const cookie = document.cookie.split('; ').find((c) => c.startsWith('XSRF-TOKEN='));

    return cookie ? decodeURIComponent(cookie.slice('XSRF-TOKEN='.length)) : '';
}
