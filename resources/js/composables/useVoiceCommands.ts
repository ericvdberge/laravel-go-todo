import { router, usePage } from '@inertiajs/vue3';
import { onBeforeUnmount, ref, watch } from 'vue';

import { useSpeech } from '@/composables/useSpeech';

// VoiceResult is what the server did with a spoken command (flashed as "voice").
export interface VoiceResult {
    transcript: string;
    action: 'add' | 'complete' | 'reopen' | 'delete';
    title: string;
    message: string;
    ok: boolean;
}

/**
 * useVoiceCommands sends each spoken sentence to the server, which adds a
 * todo or completes, reopens or deletes the one it names, and shows what it
 * did in `result` for a few seconds.
 */
export function useVoiceCommands() {
    const page = usePage();
    const sending = ref(false);
    const result = ref<VoiceResult | null>(null);
    // seconds is how long the last command took, from speaking to the answer.
    const seconds = ref(0);
    let started = 0;

    const speech = useSpeech((transcript) => {
        router.post(
            '/voice',
            { transcript },
            {
                preserveScroll: true,
                preserveState: true,
                reset: ['todos'],
                onStart: () => {
                    started = performance.now();
                    sending.value = true;
                },
                onFinish: () => {
                    seconds.value = (performance.now() - started) / 1000;
                    sending.value = false;
                },
            },
        );
    });

    let timer: ReturnType<typeof setTimeout> | undefined;
    watch(
        () => page.flash.voice as VoiceResult | undefined,
        (voice) => {
            if (!voice) return;
            result.value = voice;
            clearTimeout(timer);
            timer = setTimeout(() => (result.value = null), 6000);
        },
        { immediate: true },
    );
    onBeforeUnmount(() => clearTimeout(timer));

    return { ...speech, sending, result, seconds };
}
