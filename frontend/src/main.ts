import {createApp} from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import './style.css';
import naive from 'naive-ui'
import router from "./router";
import { install as VueMonacoEditorPlugin } from '@guolao/vue-monaco-editor'

const app = createApp(App)
const pinia = createPinia()
app.use(router)
app.use(pinia)
app.use(naive)
app.use(VueMonacoEditorPlugin, {
    paths: {
        // The recommended CDN config
        vs: 'https://cdn.jsdelivr.net/npm/monaco-editor@0.43.0/min/vs'
    },
})
app.mount('#app')

