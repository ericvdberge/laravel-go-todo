import { router, useForm, usePage } from '@inertiajs/vue3';

import type { CursorPage, Todo, TodoCounts, TodoFilter } from '@/types/todo';

type VisitOptions = NonNullable<Parameters<typeof router.visit>[1]>;

// The props of a page that lists todos: the todo page has `todos` (a cursor
// page), `counts` and `filter`; the search page has `results`.
interface TodoProps {
    todos?: CursorPage<Todo>;
    results?: Todo[];
    counts?: TodoCounts;
    filter?: TodoFilter;
}

// A change to the counts, as a difference: { total: 1, remaining: 1 }.
type CountsDelta = Partial<TodoCounts>;

// Every write shows its result at once and asks the server only for the props
// it can't work out itself (the todo page's counts, the search page's
// results). If the server refuses the write, Inertia puts the props back.
//
// The list keeps the pages already loaded, so a todo ticked in the "all" view
// stays where it is rather than jumping to its place in the order; the server
// sends the list with MatchOn("data.id"), so a later page that holds it again
// replaces it rather than listing it twice.
//
// Writes go to the server one at a time, in the order they were made:
// requests sent together may be handled in any order, and ticking a todo
// twice in a row could then leave it ticked. Each write shows its result, and
// works out what to send, when it is sent: at once, unless the one before it
// is still running.
let queue: Promise<void> = Promise.resolve();

function enqueue(send: (done: () => void) => void) {
    queue = queue.then(() => new Promise<void>((resolve) => send(resolve)));
}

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
    if (props.results) changed.results = edit(props.results);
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

// find returns the page's own copy of the todo, which may be newer than the
// one a component passed up.
function find(props: TodoProps, id: number): Todo | undefined {
    return (props.todos?.data ?? props.results ?? []).find((t) => t.id === id);
}

export function useTodos({ reload }: { reload: string[] }) {
    const newTodo = useForm({ title: '' });
    const page = usePage();

    function visit(
        method: 'post' | 'patch' | 'delete',
        url: string,
        data: Record<string, string | boolean> | ((props: TodoProps) => Record<string, string | boolean>),
        optimistic: (props: TodoProps) => Partial<TodoProps> | void,
        options: Partial<Pick<VisitOptions, 'onSuccess' | 'onError'>> = {},
    ) {
        enqueue((done) =>
            router.visit(url, {
                method,
                data: typeof data === 'function' ? data(page.props as TodoProps) : data,
                only: reload,
                preserveScroll: true,
                preserveState: true,
                optimistic: optimistic as VisitOptions['optimistic'],
                ...options,
                onFinish: () => done(),
            }),
        );
    }

    function add() {
        const title = newTodo.title;
        const now = new Date().toISOString();
        const draft: Todo = { id: nextTemporaryId--, title, completed: false, created_at: now, updated_at: now };
        newTodo.reset();
        newTodo.clearErrors();

        visit(
            'post',
            '/todos',
            { title },
            (props) => {
                // A blank title is for the server to refuse, with its message.
                if (!title.trim()) return;
                const shown = matches(draft, props.filter);
                return changeTodos(props, (todos) => (shown ? [draft, ...todos] : todos), { total: 1, remaining: 1 });
            },
            {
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
        );
    }

    // toggle flips the todo as it is when the request is sent, so each click
    // counts even when it waits behind the one before.
    function toggle(todo: Todo) {
        const flipped = (props: TodoProps) => !(find(props, todo.id) ?? todo).completed;

        visit('patch', `/todos/${todo.id}`, (props) => ({ completed: flipped(props) }), (props) => {
            const completed = flipped(props);
            const sign = completed ? 1 : -1;
            return changeTodos(
                props,
                (todos) =>
                    todos.flatMap((t) => {
                        if (t.id !== todo.id) return [t];
                        const toggled = { ...t, completed };
                        return matches(toggled, props.filter) ? [toggled] : [];
                    }),
                { completed: sign, remaining: -sign },
            );
        });
    }

    function rename(todo: Todo, title: string) {
        title = title.trim();
        if (!title) return remove(todo);
        if (title === todo.title) return;

        visit('patch', `/todos/${todo.id}`, { title }, (props) =>
            changeTodos(props, (todos) => todos.map((t) => (t.id === todo.id ? { ...t, title } : t))),
        );
    }

    function remove(todo: Todo) {
        visit('delete', `/todos/${todo.id}`, {}, (props) => {
            const current = find(props, todo.id) ?? todo;
            return changeTodos(
                props,
                (todos) => todos.filter((t) => t.id !== todo.id),
                current.completed ? { total: -1, completed: -1 } : { total: -1, remaining: -1 },
            );
        });
    }

    function clearCompleted() {
        visit('delete', '/todos', {}, (props) => {
            const completed = props.counts?.completed ?? 0;
            return changeTodos(props, (todos) => todos.filter((t) => !t.completed), {
                total: -completed,
                completed: -completed,
            });
        });
    }

    return { newTodo, add, toggle, rename, remove, clearCompleted };
}
