<script setup lang="ts">
import { filters } from '@/composables/useTodoFilter';
import type { TodoFilter } from '@/types/todo';

defineProps<{ remaining: number; completed: number }>();
const filter = defineModel<TodoFilter>('filter', { required: true });
const emit = defineEmits<{ clearCompleted: [] }>();
</script>

<template>
    <footer
        class="flex items-center justify-between border-t border-[#e3e3e0] bg-[#FDFDFC] px-4 py-2 text-xs text-[#706f6c]"
    >
        <span>{{ remaining }} {{ remaining === 1 ? 'item' : 'items' }} left</span>
        <div class="flex gap-1">
            <button
                v-for="f in filters"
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
            :disabled="!completed"
            @click="emit('clearCompleted')"
        >
            Clear completed
        </button>
    </footer>
</template>
