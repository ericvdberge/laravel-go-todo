import { router, usePage } from '@inertiajs/vue3';
import { onBeforeUnmount, ref, watch } from 'vue';

import { usePlanAhead } from '@/composables/usePlanAhead';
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
 * did in `result` for a few seconds. The server starts working out the
 * command while it is still being spoken (see usePlanAhead).
 */
export function useVoiceCommands() {
    const page = usePage();
    const sending = ref(false);
    const result = ref<VoiceResult | null>(null);
    // seconds is how long the last command took to carry out, from the moment
    // the last word was heard: about when the visitor stopped talking.
    const seconds = ref(0);
    let lastWord = 0;
    const plan = usePlanAhead();

    const words = (text: string) => {
        lastWord = performance.now();
        plan.words(text);
    };

    const speech = useSpeech((transcript, endedAt) => {
        if (endedAt) lastWord = endedAt;
        if (!lastWord) lastWord = performance.now();
        plan.finish(transcript);
        router.post(
            '/voice',
            { transcript },
            {
                preserveScroll: true,
                preserveState: true,
                reset: ['todos'],
                onStart: () => (sending.value = true),
                onFinish: () => {
                    seconds.value = (performance.now() - lastWord) / 1000;
                    lastWord = 0;
                    sending.value = false;
                },
            },
        );
    }, words);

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
    onBeforeUnmount(() => {
        clearTimeout(timer);
        plan.cancel();
    });

    return { ...speech, sending, result, seconds };
}
