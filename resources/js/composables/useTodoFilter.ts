import { computed, ref, toValue, type MaybeRefOrGetter } from 'vue';

import type { Todo, TodoFilter } from '@/types/todo';

export const filters: readonly TodoFilter[] = ['all', 'active', 'completed'];

const matches: Record<TodoFilter, (todo: Todo) => boolean> = {
    all: () => true,
    active: (todo) => !todo.completed,
    completed: (todo) => todo.completed,
};

export function useTodoFilter(todos: MaybeRefOrGetter<Todo[]>) {
    const filter = ref<TodoFilter>('all');
    const visible = computed(() => toValue(todos).filter(matches[filter.value]));

    return { filter, visible };
}
