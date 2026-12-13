<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';
import { useTemplateRef } from 'vue';

import { useDictation } from '@/composables/useDictation';

const props = defineProps<{ form: InertiaForm<{ title: string }> }>();
const emit = defineEmits<{ submit: [] }>();

const input = useTemplateRef<HTMLInputElement>('input');

// The dictated text goes into the field, not straight into the list, so it can
// be corrected before it's added.
const dictation = useDictation((text) => {
    props.form.title = props.form.title.trim() ? `${props.form.title.trim()} ${text}` : text;
    input.value?.focus();
});
const { state, error, language } = dictation;
</script>

<template>
    <form class="mb-6" @submit.prevent="emit('submit')">
        <div class="flex gap-2">
            <input
                ref="input"
                v-model="form.title"
                type="text"
                name="title"
                placeholder="What needs to be done?"
                autofocus
                class="min-w-0 flex-1 rounded-lg border border-[#e3e3e0] bg-white px-4 py-2.5 shadow-sm outline-none focus:border-[#F53003] focus:ring-2 focus:ring-[#F53003]/20"
            />
            <template v-if="dictation.supported">
                <select
                    v-model="language"
                    aria-label="Dictation language"
                    title="Dictation language"
                    :disabled="state !== 'idle'"
                    class="rounded-lg border border-[#e3e3e0] bg-white px-2 text-sm text-[#706f6c] shadow-sm outline-none focus:border-[#F53003] disabled:opacity-50"
                >
                    <option value="nl">NL</option>
                    <option value="en">EN</option>
                    <option value="auto">Auto</option>
                </select>
                <button
                    type="button"
                    :disabled="state === 'transcribing'"
                    :aria-label="state === 'recording' ? 'Stop dictating' : 'Dictate a todo'"
                    :title="state === 'recording' ? 'Stop dictating' : 'Dictate a todo'"
                    :aria-pressed="state === 'recording'"
                    class="flex w-11 items-center justify-center rounded-lg border shadow-sm disabled:opacity-50"
                    :class="
                        state === 'recording'
                            ? 'animate-pulse border-[#F53003] bg-[#F53003] text-white'
                            : 'border-[#e3e3e0] bg-white text-[#706f6c] hover:text-[#1b1b18]'
                    "
                    @click="dictation.toggle"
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
            <button
                type="submit"
                :disabled="form.processing"
                class="rounded-lg bg-[#1b1b18] px-4 py-2.5 text-sm font-medium text-white hover:bg-black disabled:opacity-50"
            >
                Add
            </button>
        </div>
        <p v-if="form.errors.title" class="mt-2 text-sm text-[#F53003]">{{ form.errors.title }}</p>
        <p v-else-if="error" class="mt-2 text-sm text-[#F53003]">{{ error }}</p>
        <p v-else-if="state === 'recording'" class="mt-2 text-sm text-[#706f6c]">Listening… click the button again when you're done.</p>
    </form>
</template>
