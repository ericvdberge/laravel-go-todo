import tailwindcss from '@tailwindcss/vite';
import vue from '@vitejs/plugin-vue';
import laravel from 'laravel-vite-plugin';
import { defineConfig } from 'vite';

export default defineConfig({
    plugins: [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.ts'],
            refresh: false,
            detectTls: false,
        }),
        vue({
            template: {
                // Let laravel-vite-plugin rewrite asset URLs in templates.
                transformAssetUrls: { base: null, includeAbsolute: false },
            },
        }),
        tailwindcss(),
    ],
    server: {
        host: 'localhost',
        watch: { ignored: ['**/database/*.sqlite*'] },
    },
});
