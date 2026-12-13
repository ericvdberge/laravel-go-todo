import { router, useForm, usePage } from '@inertiajs/vue3';

import { enqueue } from '@/lib/requestQueue';
import type { CursorPage, SimplePage, Todo, TodoCounts, TodoFilter } from '@/types/todo';

type VisitOptions = NonNullable<Parameters<typeof router.visit>[1]>;

// The props of a page that lists todos: the todo page has `todos`, `counts`
// and `filter`; the search page has `results`. Both lists are scroll props.
interface TodoProps {
    todos?: CursorPage<Todo>;
    results?: SimplePage<Todo>;
    counts?: TodoCounts;
    filter?: TodoFilter;
}

// A change to the counts, as a difference: { total: 1, remaining: 1 }.
type CountsDelta = Partial<TodoCounts>;

// Every write shows its result at once and asks the server only for the props
// it can't work out itself (the todo page's counts). If the server refuses
// the write, Inertia puts the props back.
//
// The list keeps the pages already loaded, so a todo ticked in the "all" view
// stays where it is rather than jumping to its place in the order; the server
// sends the list with MatchOn("data.id"), so a later page that holds it again
// replaces it rather than listing it twice.
//
// Writes share a queue with the infinite scroll's page loads (see
// requestQueue.ts). Each write is an ordinary Inertia request inside
// enqueue: the code in the callback runs when it's the request's turn (at
// once, unless the one before it is still running), so the change it shows
// and the data it sends start from the page as it is then.

// New todos get a negative id until the server answers with the real one.
let nextTemporaryId = -1;

export function isPending(todo: Todo): boolean {
    return todo.id < 0;
}

function matches(todo: Todo, filter: TodoFilter = 'all'): boolean {
    return filter === 'all' || todo.completed === (filter === 'completed');
}

// changeTodos applies edit to every list of todos the page has, and delta to
// its counts, as the optimistic props of a visit.
function changeTodos(props: TodoProps, edit: (todos: Todo[]) => Todo[], delta: CountsDelta = {}): Partial<TodoProps> {
    const changed: Partial<TodoProps> = {};
    if (props.todos) changed.todos = { ...props.todos, data: edit(props.todos.data) };
    if (props.results) changed.results = { ...props.results, data: edit(props.results.data) };
    if (props.counts) {
        const c = props.counts;
        changed.counts = {
            total: c.total + (delta.total ?? 0),
            remaining: c.remaining + (delta.remaining ?? 0),
            completed: c.completed + (delta.completed ?? 0),
        };
    }

    return changed;
}

function find(props: TodoProps, id: number): Todo | undefined {
    return (props.todos?.data ?? props.results?.data ?? []).find((t) => t.id === id);
}

// reload names the props to ask the server for after a write: `only` those,
// or all `except` those.
export function useTodos({ reload }: { reload: Pick<VisitOptions, 'only'> | Pick<VisitOptions, 'except'> }) {
    const newTodo = useForm({ title: '' });
    const page = usePage();

    // The options every write shares, with the queue's own (see requestQueue.ts).
    const defaults = { ...reload, preserveScroll: true, preserveState: true };

    // current returns the todo as the page holds it now, which may be newer
    // than the copy a component passed up.
    const current = (todo: Todo) => find(page.props as TodoProps, todo.id) ?? todo;

    function add() {
        const title = newTodo.title;
        const now = new Date().toISOString();
        const draft: Todo = { id: nextTemporaryId--, title, completed: false, created_at: now, updated_at: now };
        newTodo.reset();
        newTodo.clearErrors();

        enqueue((request) =>
            router
                .optimistic<TodoProps>((props) => {
                    // A blank title is for the server to refuse, with its message.
                    if (!title.trim()) return;
                    const shown = matches(draft, props.filter);
                    return changeTodos(props, (todos) => (shown ? [draft, ...todos] : todos), { total: 1, remaining: 1 });
                })
                .post(
                    '/todos',
                    { title },
                    {
                        ...defaults,
                        ...request,
                        // Swap the draft for the saved todo, which has its real id.
                        onSuccess: (page) => {
                            const created = page.flash.created as Todo | undefined;
                            if (!created) return;
                            router.replaceProp('todos', (todos: CursorPage<Todo> | undefined) =>
                                todos && { ...todos, data: todos.data.map((t) => (t.id === draft.id ? created : t)) },
                            );
                        },
                        // Give the title back, unless a new one is being typed.
                        onError: (errors) => {
                            if (!newTodo.title) newTodo.title = title;
                            if (errors.title) newTodo.setError('title', errors.title);
                        },
                    },
                ),
        );
    }

    function toggle(todo: Todo) {
        enqueue((request) => {
            // This runs when it's the request's turn, so it flips the todo as it
            // is then: each click counts, even one that waited behind another.
            const completed = !current(todo).completed;
            const sign = completed ? 1 : -1;

            router
                .optimistic<TodoProps>((props) =>
                    changeTodos(
                        props,
                        (todos) =>
                            todos.flatMap((t) => {
                                if (t.id !== todo.id) return [t];
                                const toggled = { ...t, completed };
                                return matches(toggled, props.filter) ? [toggled] : [];
                            }),
                        { completed: sign, remaining: -sign },
                    ),
                )
                .patch(`/todos/${todo.id}`, { completed }, { ...defaults, ...request });
        });
    }

    function rename(todo: Todo, title: string) {
        title = title.trim();
        if (!title) return remove(todo);
        if (title === todo.title) return;

        enqueue((request) =>
            router
                .optimistic<TodoProps>((props) =>
                    changeTodos(props, (todos) => todos.map((t) => (t.id === todo.id ? { ...t, title } : t))),
                )
                .patch(`/todos/${todo.id}`, { title }, { ...defaults, ...request }),
        );
    }

    function remove(todo: Todo) {
        enqueue((request) => {
            const delta = current(todo).completed ? { total: -1, completed: -1 } : { total: -1, remaining: -1 };

            router
                .optimistic<TodoProps>((props) =>
                    changeTodos(props, (todos) => todos.filter((t) => t.id !== todo.id), delta),
                )
                .delete(`/todos/${todo.id}`, { ...defaults, ...request });
        });
    }

    function clearCompleted() {
        enqueue((request) =>
            router
                .optimistic<TodoProps>((props) => {
                    const completed = props.counts?.completed ?? 0;
                    return changeTodos(props, (todos) => todos.filter((t) => !t.completed), {
                        total: -completed,
                        completed: -completed,
                    });
                })
                .delete('/todos', { ...defaults, ...request }),
        );
    }

    return { newTodo, add, toggle, rename, remove, clearCompleted };
}
