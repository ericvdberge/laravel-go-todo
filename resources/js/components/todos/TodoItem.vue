<script setup lang="ts">
import { computed } from 'vue';

import { useInlineEdit } from '@/composables/useInlineEdit';
import { isPending } from '@/composables/useTodos';
import type { Todo } from '@/types/todo';

const props = defineProps<{ todo: Todo }>();
const emit = defineEmits<{ toggle: []; rename: [title: string]; remove: [] }>();

// A new todo can't be changed until the server has given it an id.
const pending = computed(() => isPending(props.todo));

const { editing, draft, start, commit, cancel } = useInlineEdit('input', (title) => emit('rename', title));
</script>

<template>
    <li class="group flex items-center gap-3 px-4 py-3" :class="{ 'opacity-60': pending }" :aria-busy="pending">
        <input
            type="checkbox"
            :checked="todo.completed"
            class="size-4 accent-[#F53003]"
            :disabled="pending"
            :aria-label="`Mark ${todo.title} as ${todo.completed ? 'not done' : 'done'}`"
            @change="emit('toggle')"
        />
        <input
            v-if="editing"
            ref="input"
            v-model="draft"
            class="flex-1 rounded border border-[#e3e3e0] px-2 py-1 outline-none focus:border-[#F53003]"
            @keydown.enter="commit"
            @keydown.esc="cancel"
            @blur="commit"
        />
        <span
            v-else
            class="flex-1 cursor-text select-none"
            :class="{ 'text-[#a1a09a] line-through': todo.completed }"
            title="Double-click to edit"
            @dblclick="!pending && start(props.todo.title)"
        >
            {{ todo.title }}
        </span>
        <button
            type="button"
            class="text-[#a1a09a] opacity-0 group-hover:opacity-100 hover:text-[#F53003] focus:opacity-100 disabled:invisible"
            :disabled="pending"
            :aria-label="`Delete ${todo.title}`"
            @click="emit('remove')"
        >
            ✕
        </button>
    </li>
</template>
