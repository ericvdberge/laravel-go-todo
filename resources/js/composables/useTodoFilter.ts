import { router } from '@inertiajs/vue3';
import { computed, toValue, type MaybeRefOrGetter } from 'vue';

import type { TodoFilter } from '@/types/todo';

export const filters: readonly TodoFilter[] = ['all', 'active', 'completed'];

// The server filters the todos, so the list pages through only the matching
// ones. Changing the filter reloads the todos from their first page.
export function useTodoFilter(current: MaybeRefOrGetter<TodoFilter>) {
    const filter = computed<TodoFilter>({
        get: () => toValue(current),
        set: (value) =>
            router.get('/', value === 'all' ? {} : { filter: value }, {
                only: ['todos', 'filter'],
                reset: ['todos'],
                preserveState: true,
                preserveScroll: true,
                replace: true,
            }),
    });

    return { filter };
}
