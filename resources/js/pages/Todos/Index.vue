<script setup lang="ts">
import { Head, InfiniteScroll } from '@inertiajs/vue3';
import { computed } from 'vue';

import TodoFooter from '@/components/todos/TodoFooter.vue';
import TodoForm from '@/components/todos/TodoForm.vue';
import TodoList from '@/components/todos/TodoList.vue';
import { useTodoFilter } from '@/composables/useTodoFilter';
import { useTodos } from '@/composables/useTodos';
import { useVoiceCommands } from '@/composables/useVoiceCommands';
import AppLayout from '@/layouts/AppLayout.vue';
import type { CursorPage, Todo, TodoCounts, TodoFilter } from '@/types/todo';

defineOptions({ layout: AppLayout });

const props = defineProps<{ todos: CursorPage<Todo>; counts: TodoCounts; filter: TodoFilter }>();

const { newTodo, add, toggle, rename, remove, clearCompleted } = useTodos();
const { filter } = useTodoFilter(() => props.filter);
const {
    supported: voice,
    listening,
    starting,
    transcribing,
    heard,
    heardBy,
    recordingUrl,
    records,
    microphones,
    microphone,
    sending,
    error: voiceError,
    result,
    seconds,
    toggle: talk,
} = useVoiceCommands();

// play plays the last recording, to hear what the speech model was given.
function play() {
    void new Audio(recordingUrl.value).play();
}

const empty = computed(() => (props.counts.total ? 'Nothing here.' : 'No todos yet — add one above.'));
</script>

<template>
    <Head title="Todos" />

    <header class="mb-8 flex items-baseline justify-between">
        <h1 class="text-3xl font-semibold tracking-tight">Todos</h1>
        <span class="text-sm text-[#706f6c]">Laravel Go · Vue · PostgreSQL</span>
    </header>

    <TodoForm
        :form="newTodo"
        :voice="voice"
        :listening="listening || starting"
        @submit="add"
        @voice="talk"
    />

    <div v-if="voice" class="-mt-3 mb-6 min-h-5 text-sm" aria-live="polite">
        <p v-if="starting" class="text-[#706f6c]">Starting the microphone…</p>
        <p v-else-if="listening" class="text-[#1b1b18]">
            <span class="font-medium text-[#F53003]">Listening…</span>
            <span v-if="heard" class="italic"> “{{ heard }}”</span>
            <span v-else-if="records" class="text-xs text-[#706f6c]"> tap the mic when you're done</span>
        </p>
        <p v-else-if="transcribing || sending" class="text-[#706f6c]">
            Working on {{ heard ? `“${heard}”` : 'it' }}…
        </p>
        <p v-else-if="voiceError" class="text-[#F53003]">
            {{ voiceError }}
            <button v-if="heardBy === 'server' && recordingUrl" type="button" class="text-xs underline" @click="play">▶ play recording</button>
        </p>
        <p
            v-else-if="result"
            class="flex items-center gap-2 rounded-lg border px-3 py-2"
            :class="result.ok ? 'border-emerald-200 bg-emerald-50 text-emerald-900' : 'border-[#F53003]/30 bg-[#F53003]/5'"
        >
            <span aria-hidden="true">{{ result.ok ? '✓' : '?' }}</span>
            <span>
                {{ result.message }}
                <span class="text-xs opacity-60">
                    — {{ heardBy === 'server' ? 'the speech model heard' : 'your browser heard' }} “{{ result.transcript }}”
                    <button v-if="heardBy === 'server' && recordingUrl" type="button" class="underline hover:opacity-100" @click="play">
                        ▶ play recording</button
                    >
                    · done {{ seconds.toFixed(1) }} s after you stopped talking
                </span>
            </span>
        </p>
        <p v-else class="text-xs text-[#a1a09a]">
            Tap the mic and say “buy milk”, “complete buy milk” or “I checked my email”.
        </p>
    </div>

    <!-- Recording picks up whatever the system's default microphone hears; on a laptop
         in a dock that is often not the one in front of you. -->
    <label v-if="voice && records && microphones.length" class="-mt-4 mb-6 flex items-center gap-2 text-xs text-[#706f6c]">
        Microphone
        <select v-model="microphone" class="rounded-md border border-[#e3e3e0] bg-white px-2 py-1 text-xs text-[#1b1b18]">
            <option value="">System default</option>
            <option v-for="mic in microphones" :key="mic.id" :value="mic.id">{{ mic.label }}</option>
        </select>
    </label>

    <section class="rounded-lg border border-[#e3e3e0] bg-white shadow-sm">
        <TodoFooter
            v-if="counts.total"
            v-model:filter="filter"
            class="sticky top-0 z-10 rounded-t-lg"
            :remaining="counts.remaining"
            :completed="counts.completed"
            @clear-completed="clearCompleted"
        />
        <!-- preserve-url keeps the cursor out of the address bar, so a write
             redirects back to the first page rather than to a later one. -->
        <InfiniteScroll data="todos" only-next preserve-url>
            <TodoList :todos="todos.data" :empty="empty" @toggle="toggle" @rename="rename" @remove="remove" />
            <template #loading>
                <p class="px-4 py-3 text-center text-xs text-[#a1a09a]">Loading more todos…</p>
            </template>
        </InfiniteScroll>
    </section>

    <p class="mt-4 text-center text-xs text-[#a1a09a]">Double-click a todo to edit it.</p>
</template>
