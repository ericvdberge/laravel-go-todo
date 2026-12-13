export interface Todo {
    id: number;
    title: string;
    completed: boolean;
    created_at: string;
    updated_at: string;
}

export type TodoFilter = 'all' | 'active' | 'completed';

export type SearchMode = 'hybrid' | 'semantic' | 'text';

export interface TodoCounts {
    total: number;
    remaining: number;
    completed: number;
}

// CursorPage is a page from the server's CursorPaginate.
export interface CursorPage<T> {
    data: T[];
    path: string;
    per_page: number;
    next_cursor: string | null;
    next_page_url: string | null;
    prev_cursor: string | null;
    prev_page_url: string | null;
}

// SimplePage is a page from the server's SimplePaginate: no total, only
// whether another page follows.
export interface SimplePage<T> {
    data: T[];
    path: string;
    per_page: number;
    current_page: number;
    current_page_url: string;
    first_page_url: string;
    next_page_url: string | null;
    prev_page_url: string | null;
    from: number | null;
    to: number | null;
}
