import { router, useForm } from '@inertiajs/vue3';
import { computed, toValue, type MaybeRefOrGetter } from 'vue';

import type { Todo } from '@/types/todo';

// Keep the list where it is and the page's local state (filter, edit field)
// intact when the server redirects back after a write.
const visit = { preserveScroll: true, preserveState: true } as const;

export function useTodos(todos: MaybeRefOrGetter<Todo[]>) {
    const newTodo = useForm({ title: '' });

    const remaining = computed(() => toValue(todos).filter((todo) => !todo.completed).length);
    const completed = computed(() => toValue(todos).length - remaining.value);

    function add() {
        newTodo.post('/todos', { ...visit, onSuccess: () => newTodo.reset() });
    }

    function toggle(todo: Todo) {
        router.patch(`/todos/${todo.id}`, { completed: !todo.completed }, visit);
    }

    function rename(todo: Todo, title: string) {
        title = title.trim();
        if (!title) return remove(todo);
        if (title !== todo.title) router.patch(`/todos/${todo.id}`, { title }, visit);
    }

    function remove(todo: Todo) {
        router.delete(`/todos/${todo.id}`, visit);
    }

    function clearCompleted() {
        router.delete('/todos', visit);
    }

    return { newTodo, remaining, completed, add, toggle, rename, remove, clearCompleted };
}
