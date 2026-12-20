import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
        tailwindcss(),
    ]),
    server: {
        // Docker 内では 0.0.0.0 で待ち受けつつ、ブラウザには localhost を案内する
        host: process.env.VITE_HOST ?? 'localhost',
        hmr: {
            host: 'localhost',
            clientPort: process.env.VITE_HMR_PORT ? Number(process.env.VITE_HMR_PORT) : undefined,
        },
        watch: { ignored: ['**/storage/**'] },
    },
});
