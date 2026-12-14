<script setup lang="ts">
import { Head, router } from '@inertiajs/vue3';
import { computed, onBeforeUnmount, ref, watch } from 'vue';

import MicButton from '@/components/MicButton.vue';
import TodoList from '@/components/todos/TodoList.vue';
import { useSpeech } from '@/composables/useSpeech';
import { useTodos } from '@/composables/useTodos';
import AppLayout from '@/layouts/AppLayout.vue';
import type { SearchMode, Todo } from '@/types/todo';

defineOptions({ layout: AppLayout });

const props = defineProps<{
    q: string;
    mode: SearchMode;
    results: Todo[];
    notices: string[];
}>();

const { toggle, rename, remove } = useTodos();

const q = ref(props.q);
const mode = ref<SearchMode>(props.mode);
const searching = ref(false);

const modes: { value: SearchMode; label: string; hint: string }[] = [
    { value: 'hybrid', label: 'Hybrid', hint: 'Words and meaning, merged' },
    { value: 'semantic', label: 'Semantic', hint: 'By meaning: "groceries" finds "Buy milk"' },
    { value: 'text', label: 'Text', hint: 'Titles containing what you typed' },
];

// Ask the server again as the visitor types (debounced) or switches mode. The
// query string is the state, so a search can be bookmarked or shared.
let timer: ReturnType<typeof setTimeout> | undefined;
function search(delay: number) {
    clearTimeout(timer);
    timer = setTimeout(() => {
        router.get(
            '/search',
            { q: q.value, mode: mode.value },
            {
                preserveState: true,
                preserveScroll: true,
                replace: true,
                onStart: () => (searching.value = true),
                onFinish: () => (searching.value = false),
            },
        );
    }, delay);
}
watch(q, () => search(300));

// Searching by voice types what was said into the box, as the visitor talks.
const speech = useSpeech((text) => (q.value = text));
watch(speech.heard, (text) => {
    if (speech.listening.value) q.value = text;
});
watch(mode, () => search(0));
onBeforeUnmount(() => clearTimeout(timer));

const empty = computed(() => (props.q.trim() ? `No todos match “${props.q.trim()}”.` : 'Type to search your todos.'));
</script>

<template>
    <Head title="Search" />

    <header class="mb-8 flex items-baseline justify-between">
        <h1 class="text-3xl font-semibold tracking-tight">Search</h1>
        <span class="text-sm text-[#706f6c]">pgvector · text</span>
    </header>

    <form class="mb-4 flex gap-2" role="search" @submit.prevent="search(0)">
        <input
            v-model="q"
            type="search"
            name="q"
            :placeholder="speech.listening.value ? 'Listening…' : 'Search todos, e.g. “groceries”'"
            autofocus
            autocomplete="off"
            class="min-w-0 flex-1 rounded-lg border border-[#e3e3e0] bg-white px-4 py-2.5 shadow-sm outline-none focus:border-[#F53003] focus:ring-2 focus:ring-[#F53003]/20"
        />
        <MicButton
            v-if="speech.supported"
            :listening="speech.listening.value"
            label="Search by voice"
            @click="speech.toggle"
        />
    </form>
    <p v-if="speech.error.value" class="-mt-2 mb-4 text-sm text-[#F53003]">{{ speech.error.value }}</p>

    <div class="mb-6 flex items-center justify-between gap-3">
        <div class="flex gap-1 rounded-lg bg-[#e3e3e0]/60 p-1 text-sm" role="radiogroup" aria-label="Search mode">
            <button
                v-for="m in modes"
                :key="m.value"
                type="button"
                role="radio"
                :aria-checked="mode === m.value"
                :title="m.hint"
                class="rounded-md px-3 py-1 transition-colors"
                :class="mode === m.value ? 'bg-white shadow-sm' : 'text-[#706f6c] hover:text-[#1b1b18]'"
                @click="mode = m.value"
            >
                {{ m.label }}
            </button>
        </div>
    </div>

    <div class="mb-4 flex items-baseline justify-between gap-3 text-xs">
        <p class="text-[#706f6c]">{{ modes.find((m) => m.value === mode)?.hint }}</p>
        <span class="shrink-0 text-[#a1a09a]" aria-live="polite">
            <template v-if="searching">Searching…</template>
            <template v-else-if="q.trim()">
                {{ results.length }} result{{ results.length === 1 ? '' : 's' }}
            </template>
        </span>
    </div>

    <p
        v-for="notice in notices"
        :key="notice"
        class="mb-4 rounded-lg border border-[#F53003]/30 bg-[#F53003]/5 px-4 py-3 text-sm text-[#1b1b18]"
    >
        {{ notice }}
    </p>

    <section
        class="overflow-hidden rounded-lg border border-[#e3e3e0] bg-white shadow-sm transition-opacity"
        :class="{ 'opacity-60': searching }"
    >
        <TodoList :todos="results" :empty="empty" @toggle="toggle" @rename="rename" @remove="remove" />
    </section>

    <p v-if="results.length" class="mt-4 text-center text-xs text-[#a1a09a]">
        Best match first. Double-click a todo to edit it.
    </p>
</template>
