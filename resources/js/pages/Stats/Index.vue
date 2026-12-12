<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';
import { computed } from 'vue';

import AppLayout from '@/layouts/AppLayout.vue';

defineOptions({ layout: AppLayout });

const props = defineProps<{ total: number; completed: number; remaining: number }>();

const percent = computed(() => (props.total ? Math.round((props.completed / props.total) * 100) : 0));

const tiles = computed(() => [
    { label: 'Total', value: props.total },
    { label: 'Open', value: props.remaining },
    { label: 'Done', value: props.completed },
]);
</script>

<template>
    <Head title="Stats" />

    <header class="mb-8 flex items-baseline justify-between">
        <h1 class="text-3xl font-semibold tracking-tight">Stats</h1>
        <span class="text-sm text-[#706f6c]">{{ percent }}% done</span>
    </header>

    <section class="grid grid-cols-3 gap-3">
        <div
            v-for="tile in tiles"
            :key="tile.label"
            class="rounded-lg border border-[#e3e3e0] bg-white px-4 py-5 shadow-sm"
        >
            <p class="text-xs tracking-wide text-[#706f6c] uppercase">{{ tile.label }}</p>
            <p class="mt-1 text-3xl font-semibold tabular-nums">{{ tile.value }}</p>
        </div>
    </section>

    <div class="mt-6 h-2 overflow-hidden rounded-full bg-[#e3e3e0]">
        <div class="h-full bg-[#F53003] transition-all" :style="{ width: `${percent}%` }" />
    </div>

    <p class="mt-6 text-center text-sm text-[#706f6c]">
        <Link href="/" class="underline underline-offset-4 hover:text-[#1b1b18]">Back to your todos</Link>
    </p>
</template>
