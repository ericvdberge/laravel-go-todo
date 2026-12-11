<script setup lang="ts">
import { Head, router, useForm } from '@inertiajs/vue3';
import { computed, nextTick, ref } from 'vue';

interface Todo {
    id: number;
    title: string;
    completed: boolean;
    created_at: string;
    updated_at: string;
}

type Filter = 'all' | 'active' | 'completed';

const props = defineProps<{ todos: Todo[] }>();

const form = useForm({ title: '' });
const filter = ref<Filter>('all');
const editingId = ref<number | null>(null);
const editTitle = ref('');
const editInput = ref<HTMLInputElement[]>([]);

const remaining = computed(() => props.todos.filter((t) => !t.completed).length);
const completedCount = computed(() => props.todos.length - remaining.value);
const visible = computed(() =>
    props.todos.filter((t) =>
        filter.value === 'all' ? true : filter.value === 'active' ? !t.completed : t.completed,
    ),
);

const opts = { preserveScroll: true, preserveState: true };

function add() {
    form.post('/todos', { ...opts, onSuccess: () => form.reset() });
}

function toggle(todo: Todo) {
    router.patch(`/todos/${todo.id}`, { completed: !todo.completed }, opts);
}

function remove(todo: Todo) {
    router.delete(`/todos/${todo.id}`, opts);
}

function clearCompleted() {
    router.delete('/todos', opts);
}

async function startEdit(todo: Todo) {
    editingId.value = todo.id;
    editTitle.value = todo.title;
    await nextTick();
    editInput.value[0]?.focus();
}

function saveEdit(todo: Todo) {
    if (editingId.value !== todo.id) return;
    editingId.value = null;
    const title = editTitle.value.trim();
    if (!title) return remove(todo);
    if (title !== todo.title) router.patch(`/todos/${todo.id}`, { title }, opts);
}
</script>

<template>
    <Head title="Todos" />

    <div class="min-h-screen bg-[#FDFDFC] px-4 py-16 font-sans text-[#1b1b18]">
        <main class="mx-auto w-full max-w-lg">
            <header class="mb-8 flex items-baseline justify-between">
                <h1 class="text-3xl font-semibold tracking-tight">
                    Todos
                </h1>
                <span class="text-sm text-[#706f6c]">Laravel Go · Vue · SQLite</span>
            </header>

            <form class="mb-6" @submit.prevent="add">
                <div class="flex gap-2">
                    <input
                        v-model="form.title"
                        type="text"
                        name="title"
                        placeholder="What needs to be done?"
                        autofocus
                        class="flex-1 rounded-lg border border-[#e3e3e0] bg-white px-4 py-2.5 shadow-sm outline-none focus:border-[#F53003] focus:ring-2 focus:ring-[#F53003]/20"
                    />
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

            <section class="overflow-hidden rounded-lg border border-[#e3e3e0] bg-white shadow-sm">
                <ul v-if="visible.length" class="divide-y divide-[#e3e3e0]">
                    <li v-for="todo in visible" :key="todo.id" class="group flex items-center gap-3 px-4 py-3">
                        <input
                            type="checkbox"
                            :checked="todo.completed"
                            class="size-4 accent-[#F53003]"
                            :aria-label="`Mark ${todo.title} as ${todo.completed ? 'not done' : 'done'}`"
                            @change="toggle(todo)"
                        />
                        <input
                            v-if="editingId === todo.id"
                            ref="editInput"
                            v-model="editTitle"
                            class="flex-1 rounded border border-[#e3e3e0] px-2 py-1 outline-none focus:border-[#F53003]"
                            @keydown.enter="saveEdit(todo)"
                            @keydown.esc="editingId = null"
                            @blur="saveEdit(todo)"
                        />
                        <span
                            v-else
                            class="flex-1 cursor-text select-none"
                            :class="{ 'text-[#a1a09a] line-through': todo.completed }"
                            title="Double-click to edit"
                            @dblclick="startEdit(todo)"
                        >
                            {{ todo.title }}
                        </span>
                        <button
                            type="button"
                            class="text-[#a1a09a] opacity-0 group-hover:opacity-100 hover:text-[#F53003] focus:opacity-100"
                            :aria-label="`Delete ${todo.title}`"
                            @click="remove(todo)"
                        >
                            ✕
                        </button>
                    </li>
                </ul>
                <p v-else class="px-4 py-10 text-center text-sm text-[#706f6c]">
                    {{ todos.length ? 'Nothing here.' : 'No todos yet — add one above.' }}
                </p>

                <footer
                    v-if="todos.length"
                    class="flex items-center justify-between border-t border-[#e3e3e0] bg-[#FDFDFC] px-4 py-2 text-xs text-[#706f6c]"
                >
                    <span>{{ remaining }} {{ remaining === 1 ? 'item' : 'items' }} left</span>
                    <div class="flex gap-1">
                        <button
                            v-for="f in ['all', 'active', 'completed'] as const"
                            :key="f"
                            type="button"
                            class="rounded px-2 py-1 capitalize"
                            :class="filter === f ? 'bg-[#1b1b18] text-white' : 'hover:bg-[#f0f0ee]'"
                            @click="filter = f"
                        >
                            {{ f }}
                        </button>
                    </div>
                    <button
                        type="button"
                        class="hover:text-[#F53003] disabled:invisible"
                        :disabled="!completedCount"
                        @click="clearCompleted"
                    >
                        Clear completed
                    </button>
                </footer>
            </section>

            <p class="mt-4 text-center text-xs text-[#a1a09a]">Double-click a todo to edit it.</p>
        </main>
    </div>
</template>
