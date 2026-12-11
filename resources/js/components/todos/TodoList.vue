<script setup lang="ts">
import TodoItem from '@/components/todos/TodoItem.vue';
import type { Todo } from '@/types/todo';

defineProps<{ todos: Todo[]; empty: string }>();
const emit = defineEmits<{ toggle: [todo: Todo]; rename: [todo: Todo, title: string]; remove: [todo: Todo] }>();
</script>

<template>
    <ul v-if="todos.length" class="divide-y divide-[#e3e3e0]">
        <TodoItem
            v-for="todo in todos"
            :key="todo.id"
            :todo="todo"
            @toggle="emit('toggle', todo)"
            @rename="(title) => emit('rename', todo, title)"
            @remove="emit('remove', todo)"
        />
    </ul>
    <p v-else class="px-4 py-10 text-center text-sm text-[#706f6c]">{{ empty }}</p>
</template>
