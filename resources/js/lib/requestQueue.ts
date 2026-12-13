// Requests that change or load a page's todos go to the server one at a
// time, in the order they were made:
//
// - Writes sent together may be handled in any order, and ticking a todo
//   twice in a row could then leave it ticked.
// - A page of todos that arrives while an optimistic write is still running
//   is thrown away by Inertia (it keeps the optimistic list), though the
//   infinite scroll has moved past it, so its todos would never show.
//
// send runs when the requests before it have finished, and calls done when
// its own has; it must call done exactly once, whatever happens.
let queue: Promise<void> = Promise.resolve();

export function enqueue(send: (done: () => void) => void) {
    queue = queue.then(
        () =>
            new Promise<void>((resolve) => {
                try {
                    send(resolve);
                } catch (error) {
                    // Keep the queue moving: a rejected queue would run nothing more.
                    console.error(error);
                    resolve();
                }
            }),
    );
}
