<script setup lang="ts">
import { Head, InfiniteScroll } from '@inertiajs/vue3';
import { computed } from 'vue';

import TodoFooter from '@/components/todos/TodoFooter.vue';
import TodoForm from '@/components/todos/TodoForm.vue';
import TodoList from '@/components/todos/TodoList.vue';
import { useTodoFilter } from '@/composables/useTodoFilter';
import { useTodos } from '@/composables/useTodos';
import AppLayout from '@/layouts/AppLayout.vue';
import type { CursorPage, Todo, TodoCounts, TodoFilter } from '@/types/todo';

defineOptions({ layout: AppLayout });

const props = defineProps<{ todos: CursorPage<Todo>; counts: TodoCounts; filter: TodoFilter }>();

// The list changes at once; the server is asked only for the counts.
const { newTodo, add, toggle, rename, remove, clearCompleted } = useTodos({ reload: ['counts'] });
const { filter } = useTodoFilter(() => props.filter);

const empty = computed(() => (props.counts.total ? 'Nothing here.' : 'No todos yet — add one above.'));
</script>

<template>
    <Head title="Todos" />

    <header class="mb-8 flex items-baseline justify-between">
        <h1 class="text-3xl font-semibold tracking-tight">Todos</h1>
        <span class="text-sm text-[#706f6c]">Laravel Go · Vue · PostgreSQL</span>
    </header>

    <TodoForm :form="newTodo" @submit="add" />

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
