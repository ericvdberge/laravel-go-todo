import { router, useForm } from '@inertiajs/vue3';

import type { Todo } from '@/types/todo';

// Keep the page's local state (edit field) and scroll position when the server
// redirects back after a write. The todo list restarts from its first page
// instead of merging that page into the pages already loaded, which would keep
// deleted todos and put new ones at the bottom.
const visit = { preserveScroll: true, preserveState: true, reset: ['todos'] };

export function useTodos() {
    const newTodo = useForm({ title: '' });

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

    return { newTodo, add, toggle, rename, remove, clearCompleted };
}
