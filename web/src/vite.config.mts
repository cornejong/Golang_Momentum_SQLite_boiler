import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import { resolve } from 'path';

// https://vitejs.dev/config/
export default defineConfig((mode) => {
    const isDevBuild = process.env.VITE_BUILD_TYPE === 'development';

    return {
        publicDir: "./public",
        base: "/assets/dist/",
        plugins: [react({
            jsxRuntime: 'automatic',
            jsxImportSource: 'react'
        })],
        resolve: {
            alias: {
                "@": resolve(__dirname, "./js")
            }
        },
        build: {
            sourcemap: true, //isDevBuild,
            minify: true, // !isDevBuild,

            outDir: '../dist',
            watch: {},
            manifest: true,
            rollupOptions: {
                input: './js/Main.tsx',
                output: {
                    entryFileNames: 'assets/_js/[name].js',
                    chunkFileNames: 'assets/_js/[name]-[hash].js',
                    assetFileNames: ({ name }) => {
                        if (/\.(css)$/.test(name ?? '')) {
                            return 'assets/_css/[name][extname]';
                        }
                        return 'assets/_assets/[name]-[hash][extname]';
                    },
                },
            },
        },
        server: {
            host: 'localhost',
            port: 5173,
            strictPort: true,

            open: false,
            force: true,
            hmr: {
                port: 5173,
                host: 'localhost',
                overlay: true,
            },
            cors: {
                origin: ['http://localhost:11111', 'http://127.0.0.1:11111'],
                credentials: true,
            },

        },
        define: {
            // __DEV__: isDevBuild,
            // 'process.env.NODE_ENV': JSON.stringify(isDevBuild ? 'development' : 'production'),
            // 'process.env.REACT_APP_ENV': JSON.stringify(isDevBuild ? 'development' : 'production'),
        },
    }
});
