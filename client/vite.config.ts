import {defineConfig} from 'vite'
import vue from "@vitejs/plugin-vue"
// @ts-ignore
import path from 'path'
import { fileURLToPath } from 'node:url'


const __dirname = path.dirname(fileURLToPath(import.meta.url))
const videoJsElements = new Set(['video-player', 'video-skin', 'media-i18n', 'hlsjs-video'])


export default defineConfig({
    server: {
        host: '0.0.0.0',
        port: Number(process.env.PORT) || 3600,
        fs: {
            allow: [path.resolve(__dirname, '.'), path.resolve(__dirname, '..')],
        },
        proxy: {
            "/api": {
                target: process.env.API_TARGET || `http://127.0.0.1:3601`,
                changeOrigin: true,
            }
        },
    },


    plugins: [
        vue({
            template: {
                compilerOptions: {
                    isCustomElement: (tag) => videoJsElements.has(tag),
                },
            },
        }),
    ],
    dev: {sourcemap: {js: true, css: true}},
    esbuild: {
        drop: ['console', 'debugger'],
    },
    resolve: {
        alias: {
            '@': path.resolve(__dirname, './src'),
        },
    },

})
