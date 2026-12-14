<script setup lang="ts">
import type { InertiaForm } from '@inertiajs/vue3';

import MicButton from '@/components/MicButton.vue';

defineProps<{
    form: InertiaForm<{ title: string }>;
    // Voice: shown only where the browser can recognize speech.
    voice: boolean;
    listening: boolean;
}>();
const emit = defineEmits<{ submit: []; voice: [] }>();
</script>

<template>
    <form class="mb-6" @submit.prevent="emit('submit')">
        <div class="flex gap-2">
            <input
                v-model="form.title"
                type="text"
                name="title"
                placeholder="What needs to be done?"
                autofocus
                class="min-w-0 flex-1 rounded-lg border border-[#e3e3e0] bg-white px-4 py-2.5 shadow-sm outline-none focus:border-[#F53003] focus:ring-2 focus:ring-[#F53003]/20"
            />
            <MicButton v-if="voice" :listening="listening" label="Talk to your todos" @click="emit('voice')" />
            <button
                type="submit"
                :disabled="form.processing"
                class="rounded-lg bg-[#1b1b18] px-4 py-2.5 text-sm font-medium text-white hover:bg-black disabled:opacity-50"
            >
                Add
            </button>
        </div>
        <p v-if="form.errors.title" class="mt-2 text-sm text-[#F53003]">{{ form.errors.title }}</p>
    </form>
</template>
