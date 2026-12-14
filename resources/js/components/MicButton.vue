<script setup lang="ts">
import type { DictationState } from '@/composables/useDictation';

// The dictation button: a microphone, a stop square while recording, and a
// spinner while the clip is transcribed. useDictation does the work.
defineProps<{ state: DictationState }>();
const emit = defineEmits<{ toggle: [] }>();
</script>

<template>
    <button
        type="button"
        :disabled="state === 'transcribing'"
        :aria-label="state === 'recording' ? 'Stop dictating' : 'Dictate'"
        :title="state === 'recording' ? 'Stop dictating' : 'Dictate'"
        :aria-pressed="state === 'recording'"
        class="flex w-11 shrink-0 items-center justify-center rounded-lg border shadow-sm disabled:opacity-50"
        :class="
            state === 'recording'
                ? 'animate-pulse border-[#F53003] bg-[#F53003] text-white'
                : 'border-[#e3e3e0] bg-white text-[#706f6c] hover:text-[#1b1b18]'
        "
        @click="emit('toggle')"
    >
        <svg v-if="state === 'transcribing'" class="size-5 animate-spin" viewBox="0 0 24 24" fill="none" aria-hidden="true">
            <circle cx="12" cy="12" r="9" stroke="currentColor" stroke-width="2.5" opacity="0.25" />
            <path d="M21 12a9 9 0 0 0-9-9" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" />
        </svg>
        <svg v-else-if="state === 'recording'" class="size-4" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
            <rect x="5" y="5" width="14" height="14" rx="2" />
        </svg>
        <svg v-else class="size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
            <rect x="9" y="3" width="6" height="12" rx="3" />
            <path d="M5 11a7 7 0 0 0 14 0M12 18v3" />
        </svg>
    </button>
</template>
