<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

// Used as a persistent layout (defineOptions({ layout })), so this component
// stays mounted while Inertia swaps the page inside it.
const page = usePage();

const links = [
    { href: '/', label: 'Todos' },
    { href: '/search', label: 'Search' },
    { href: '/stats', label: 'Stats' },
];

// page.url includes the query string (/search?q=milk), so compare paths.
const path = computed(() => page.url.split('?')[0]);
</script>

<template>
    <div class="min-h-screen bg-[#FDFDFC] px-4 py-16 font-sans text-[#1b1b18]">
        <main class="mx-auto w-full max-w-lg">
            <nav class="mb-10 flex gap-1 text-sm">
                <Link
                    v-for="link in links"
                    :key="link.href"
                    :href="link.href"
                    prefetch
                    class="rounded-md px-3 py-1.5 transition-colors"
                    :class="path === link.href ? 'bg-[#1b1b18] text-white' : 'text-[#706f6c] hover:bg-[#e3e3e0]/60'"
                >
                    {{ link.label }}
                </Link>
            </nav>

            <slot />
        </main>
    </div>
</template>
