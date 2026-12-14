<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';
import { useTemplateRef } from 'vue';

import MicButton from '@/components/MicButton.vue';
import { useDictation } from '@/composables/useDictation';

const props = defineProps<{ form: InertiaForm<{ title: string }> }>();
const emit = defineEmits<{ submit: [] }>();

const input = useTemplateRef<HTMLInputElement>('input');

// The dictated text goes into the field, not straight into the list, so it can
// be corrected before it's added.
const dictation = useDictation((spoken) => {
    const text = spoken.replace(/\.$/, ''); // Parakeet ends a sentence with a period; a todo doesn't
    props.form.title = props.form.title.trim() ? `${props.form.title.trim()} ${text}` : text;
    input.value?.focus();
});
const { state, error } = dictation;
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
            <MicButton v-if="dictation.supported" :state="state" @toggle="dictation.toggle" />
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
