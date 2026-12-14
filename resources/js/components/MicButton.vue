<script setup lang="ts">
defineProps<{ listening: boolean; label: string }>();
const emit = defineEmits<{ click: [] }>();
</script>

<template>
    <button
        type="button"
        :aria-label="listening ? 'Stop listening' : label"
        :aria-pressed="listening"
        :title="listening ? 'Stop listening' : label"
        class="relative grid size-11 shrink-0 place-items-center rounded-lg border shadow-sm transition-colors"
        :class="
            listening
                ? 'border-[#F53003] bg-[#F53003] text-white'
                : 'border-[#e3e3e0] bg-white text-[#706f6c] hover:border-[#F53003] hover:text-[#F53003]'
        "
        @click="emit('click')"
    >
        <span v-if="listening" class="absolute inset-0 animate-ping rounded-lg bg-[#F53003]/40" />
        <svg class="relative size-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <rect x="9" y="2" width="6" height="12" rx="3" />
            <path d="M5 10a7 7 0 0 0 14 0M12 17v5M8 22h8" />
        </svg>
    </button>
</template>
