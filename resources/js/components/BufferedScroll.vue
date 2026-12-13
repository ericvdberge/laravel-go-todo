<script setup lang="ts" generic="T">
import { InfiniteScroll } from '@inertiajs/vue3';
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from 'vue';

import { enqueue, type QueuedRequest } from '@/lib/requestQueue';

// BufferedScroll is an infinite scroll that stays a page ahead of the
// visitor. It shows `pageSize` items and holds the next page already loaded:
// when the visitor nears the end, it shows that page at once and loads the
// one after it in the background. So on first load the server sends two
// pages (one shown, one held), and scrolling doesn't wait for a request
// unless the visitor outruns the server.
//
// Inertia's <InfiniteScroll> keeps the paging state and merges each page into
// the prop; it runs in manual mode, and this component decides when to fetch.
//
// Give it a `key` that changes with the list's query (a filter, a search):
// the new list then starts afresh, and unmounting the old one cancels the
// page it was still loading, so that page can't end up in the new list.

const props = withDefaults(
    defineProps<{
        // The scroll prop's name, as the server sends it.
        data: string;
        // Every item loaded so far: the prop's `data`.
        items: T[];
        pageSize?: number;
        // How far below the viewport, in pixels, the end of the shown items may be
        // and still count as near. Showing held items costs nothing, so this
        // can be small; it's the fetching that runs a page ahead.
        margin?: number;
    }>(),
    { pageSize: 20, margin: 300 },
);

defineSlots<{
    default(props: { items: T[] }): unknown;
    loading(): unknown;
}>();

interface ScrollHandle {
    fetchNext(options?: Partial<QueuedRequest>): void;
    hasNext(): boolean;
}

const scroll = useTemplateRef<ScrollHandle>('scroll');
const end = useTemplateRef<HTMLElement>('end');

const shown = ref(props.pageSize);
const fetching = ref(false);
const visible = computed(() => props.items.slice(0, shown.value));
// Only when the visitor has caught up with the server is there anything to wait for.
const waiting = computed(() => fetching.value && shown.value >= props.items.length);

function nearEnd(): boolean {
    const el = end.value;
    return !!el && el.getBoundingClientRect().top < window.innerHeight + props.margin;
}

// fill shows the next page from the buffer when the visitor is near the end,
// then tops the buffer up.
function fill() {
    if (nearEnd() && shown.value < props.items.length) {
        shown.value = Math.min(shown.value + props.pageSize, props.items.length);
        // Still near the end on a tall screen? Show another page.
        void nextTick(fill);
    }
    prefetch();
}

// prefetch loads the next page while fewer than a page of items is held back.
function prefetch() {
    if (fetching.value || props.items.length - shown.value >= props.pageSize || !scroll.value?.hasNext()) return;

    fetching.value = true;
    enqueue((request) => {
        const onFinish = () => {
            fetching.value = false;
            request.onFinish();
        };
        // Unmounted while waiting in the queue, or nothing left to load.
        if (!scroll.value?.hasNext()) return onFinish();
        // A cancelled fetch (it timed out) leaves the page to load; the next
        // fill asks for it again.
        scroll.value.fetchNext({ ...request, onFinish });
    });
}

// A page arrived, or todos were added or removed.
watch(
    () => props.items.length,
    () => void nextTick(fill),
);

let observer: IntersectionObserver | undefined;

onMounted(() => {
    observer = new IntersectionObserver(fill, { rootMargin: `0px 0px ${props.margin}px 0px` });
    if (end.value) observer.observe(end.value);
    fill();
});

onBeforeUnmount(() => observer?.disconnect());
</script>

<template>
    <!-- preserve-url keeps the page number out of the address bar, so a write
         redirects back to the first page rather than to a later one. -->
    <InfiniteScroll ref="scroll" :data="data" manual only-next preserve-url>
        <slot :items="visible" />
        <div ref="end" aria-hidden="true" />
        <slot v-if="waiting" name="loading" />
    </InfiniteScroll>
</template>
