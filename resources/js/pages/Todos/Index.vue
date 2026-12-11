<script setup lang="ts">
import { Head } from '@inertiajs/vue3';
import { computed } from 'vue';

import TodoFooter from '@/components/todos/TodoFooter.vue';
import TodoForm from '@/components/todos/TodoForm.vue';
import TodoList from '@/components/todos/TodoList.vue';
import { useTodoFilter } from '@/composables/useTodoFilter';
import { useTodos } from '@/composables/useTodos';
import type { Todo } from '@/types/todo';

const props = defineProps<{ todos: Todo[] }>();

const { newTodo, remaining, completed, add, toggle, rename, remove, clearCompleted } = useTodos(() => props.todos);
const { filter, visible } = useTodoFilter(() => props.todos);

const empty = computed(() => (props.todos.length ? 'Nothing here.' : 'No todos yet — add one above.'));
</script>

<template>
    <Head title="Todos" />

    <div class="min-h-screen bg-[#FDFDFC] px-4 py-16 font-sans text-[#1b1b18]">
        <main class="mx-auto w-full max-w-lg">
            <header class="mb-8 flex items-baseline justify-between">
                <h1 class="text-3xl font-semibold tracking-tight">Todos</h1>
                <span class="text-sm text-[#706f6c]">Laravel Go · Vue · SQLite</span>
            </header>

            <TodoForm :form="newTodo" @submit="add" />

            <section class="overflow-hidden rounded-lg border border-[#e3e3e0] bg-white shadow-sm">
                <TodoList :todos="visible" :empty="empty" @toggle="toggle" @rename="rename" @remove="remove" />
                <TodoFooter
                    v-if="todos.length"
                    v-model:filter="filter"
                    :remaining="remaining"
                    :completed="completed"
                    @clear-completed="clearCompleted"
                />
            </section>

            <p class="mt-4 text-center text-xs text-[#a1a09a]">Double-click a todo to edit it.</p>
        </main>
    </div>
</template>
