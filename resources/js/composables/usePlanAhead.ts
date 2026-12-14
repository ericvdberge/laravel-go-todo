/**
 * usePlanAhead asks the server to work out a spoken command while it is still
 * being spoken. Each time the words so far settle for a moment, they are sent
 * to /voice/plans, which asks the assistant what to do and keeps the answer.
 * When the visitor stops talking and the sentence is final, the server already
 * knows the answer if the words didn't change, so the command is carried out
 * at once. Nothing is changed until the final sentence is sent to /voice.
 *
 * `delay` must be longer than the gaps between words: a plan for half a
 * sentence is wasted, and on a CPU the model works on one request at a time,
 * so the plan for the whole sentence would wait behind it.
 */
export function usePlanAhead(delay = 400) {
    let timer: ReturnType<typeof setTimeout> | undefined;
    let planned = '';
    let request: AbortController | undefined;

    function cancel() {
        clearTimeout(timer);
        request?.abort();
        request = undefined;
        planned = '';
    }

    // words is called with the words heard so far.
    function words(text: string) {
        const key = planKey(text);
        clearTimeout(timer);
        if (key === planned) return;
        if (key.split(' ').length < 2) return; // one word says too little to plan for
        timer = setTimeout(() => send(text, key), delay);
    }

    // finish is called with the final sentence, just before it is sent to
    // /voice. A plan for other words is dropped, so the model can start on
    // these at once instead of finishing the old plan first.
    function finish(text: string) {
        clearTimeout(timer);
        if (planKey(text) !== planned) cancel();
        request = undefined;
        planned = '';
    }

    function send(text: string, key: string) {
        request?.abort();
        request = new AbortController();
        planned = key;
        fetch('/voice/plans', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
                Accept: 'application/json',
                'X-XSRF-TOKEN': cookie('XSRF-TOKEN'),
            },
            body: JSON.stringify({ transcript: text }),
            signal: request.signal,
        }).catch(() => {
            // Planning only saves time: /voice works out the command itself.
        });
    }

    return { words, finish, cancel };
}

// planKey matches the server's: the words, lowercased, without punctuation.
function planKey(text: string): string {
    return text
        .toLowerCase()
        .split(/[^\p{L}\p{N}]+/u)
        .filter(Boolean)
        .join(' ');
}

function cookie(name: string): string {
    const match = document.cookie.match(new RegExp(`(?:^|; )${name}=([^;]*)`));
    return match ? decodeURIComponent(match[1]) : '';
}
