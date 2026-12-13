// Requests that change or load a page's todos go to the server one at a
// time, in the order they were made:
//
// - Writes sent together may be handled in any order, and ticking a todo
//   twice in a row could then leave it ticked.
// - A page of todos that arrives while an optimistic write is still running
//   is thrown away by Inertia (it keeps the optimistic list), though the
//   infinite scroll has moved past it, so its todos would never show.
//
// There is no worker that takes requests off the queue: each enqueue chains
// a promise onto the last, and the next request starts when the one before
// it resolves, which its onFinish does.

// A request that hasn't finished after this long is cancelled, so it can't
// hold up the ones behind it. Cancelling, rather than only moving on, keeps
// the order: a cancelled request's response is ignored when it comes, and
// Inertia takes back the change it showed.
const timeoutMs = 15_000;

// QueuedRequest holds the visit options that tie a request to the queue:
// spread them into the Inertia call's options.
export interface QueuedRequest {
    onFinish: () => void;
    onCancelToken: (token: { cancel: () => void }) => void;
}

let queue: Promise<void> = Promise.resolve();

// enqueue runs send when the requests before it have finished. send starts
// one Inertia request with the given options; Inertia calls onFinish however
// the request ends (success, error, or cancelled). A send that starts no
// request must call onFinish itself.
export function enqueue(send: (request: QueuedRequest) => void) {
    queue = queue.then(
        () =>
            new Promise<void>((resolve) => {
                let cancel: (() => void) | undefined;
                const timer = setTimeout(() => {
                    console.warn(`A request took over ${timeoutMs / 1000}s; cancelling it so the next one can go.`);
                    cancel?.();
                    // Cancelling finishes the request, which resolves; this is in
                    // case it doesn't.
                    resolve();
                }, timeoutMs);
                const onFinish = () => {
                    clearTimeout(timer);
                    resolve();
                };

                try {
                    send({ onFinish, onCancelToken: (token) => (cancel = token.cancel) });
                } catch (error) {
                    // Keep the queue moving: a rejected queue would run nothing more.
                    console.error(error);
                    onFinish();
                }
            }),
    );
}
