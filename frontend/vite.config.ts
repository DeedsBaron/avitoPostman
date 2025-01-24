import { fileURLToPath, URL } from 'node:url'

import vue from '@vitejs/plugin-vue'
import autoprefixer from 'autoprefixer'

import tailwind from 'tailwindcss'
import { defineConfig } from 'vite'
import Markdown from 'vite-plugin-vue-markdown'
import MarkdownItPrism from 'markdown-it-prism';


// https://vite.dev/config/
export default defineConfig({
  css: {
    postcss: {
      plugins: [tailwind(), autoprefixer()],
    },
  },
  plugins: [
    vue({
      include: [/\.vue$/, /\.md$/],
    }),
    Markdown(
        {
          markdownItOptions: {
            html: true,
          },
          markdownItSetup(md) {
            md.use(MarkdownItPrism); // Add syntax highlighting
          },
        }
    ),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },
  base: './', // Use relative base path for Wails
})