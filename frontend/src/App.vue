<script lang="ts">
import {defineComponent} from 'vue'
import {GlobalThemeOverrides, NConfigProvider, NMessageProvider, useNotification} from 'naive-ui'

import {Login} from "./pages";
import useConfig from './hooks/useConfig'
import {useRouter} from "vue-router";

const themeOverrides: GlobalThemeOverrides = {
  common: {
    fontFamily: 'fontFamily: \'"Mono", monospace\'',
  },
  Input: {
    color: '#231F1F',
    colorFocus: '#2D2B2B',
    borderHover: '1px solid #73DC8C',
  },
  Dropdown: {
    color: '#333131'
  },
  Button: {
    color: '#73DC8C',
    textColor: '#1C1818',
    borderHover: '1px solid #73DC8C',
  },
  Layout: {
    color: '#1C1818',
    siderColor: '#1C1818'
  },
  List: {
    color: '#231F1F',
  },
  Split: {
    resizableTriggerColor: '#2D2929',
    resizableTriggerColorHover: '#73DC8C',
  },
  Scrollbar: {
    railInsetHorizontal: '2px 3px 3px auto',
  },
  Popover: {
    color: '#2C2827',
    borderRadius: '15px'
  },
}

export default defineComponent({
  name: 'App',
  components: {Login, NConfigProvider, NMessageProvider},
  setup() {
    const {theme, changeTheme} = useConfig()
    const router = useRouter();
    console.log('theme', theme)
    return {
      theme,
      changeTheme,
      themeOverrides,
      router,
    }
  },
  mounted() {
    this.router.push('/login')

    document.querySelectorAll('.n-input input, .n-textarea textarea, .n-input [contenteditable="true"]').forEach(el => {
      el.setAttribute('spellcheck', 'false');
      el.setAttribute('autocomplete', 'off');
      el.setAttribute('autocorrect', 'off');
      el.setAttribute('autocapitalize', 'off');
    });
  }
})
</script>

<template>
  <n-config-provider class="provider" :theme="theme" :theme-overrides="themeOverrides">
    <n-loading-bar-provider>
      <n-notification-provider>
        <n-dialog-provider>
          <n-message-provider>
            <router-view></router-view>
          </n-message-provider>
        </n-dialog-provider>
      </n-notification-provider>
    </n-loading-bar-provider>
  </n-config-provider>
</template>

<style>
@font-face {
  font-family: 'Mono';
  src: url('./assets/fonts/MartianMono-StdRg.woff2') format('woff2');
  font-weight: normal;
  font-style: normal;
}

@font-face {
  font-family: 'SansSerif';
  src: url('./assets/fonts/MartianMono-StdLt.woff2') format('woff2');
  font-weight: normal;
  font-style: normal;
}

body {
  font-family: 'Mono', monospace;
  background-color: #1C1818;
  overflow: hidden;
}

.n-input, .n-button, .n-card, .n-config-provider {
  font-family: 'Mono', monospace !important;
}

.n-avatar {
  background-color: transparent !important;
}

.provider {
  background-color: #1C1818;
}

.n-table th {
  background-color: #323030;
}

.n-table td {
  background-color: #2C2827;
}

.n-table {
  background-color: #2C2827;
}

.n-table.n-table--bordered {
  border: 1px solid #959090;
  border-radius: 10px;
}

#monaco-info .monaco-editor .monaco-editor-background {
  background-color: #231F1F !important;
}

#monaco-info .monaco-editor .margin {
  background-color: #231F1F !important;
}

[id^="monaco-message-editor"] .monaco-editor .monaco-editor-background,
[id^="monaco-message-editor"] .monaco-editor .margin {
  background-color: #2C2827 !important;
}

#monaco-tooltip .monaco-editor .monaco-editor-background {
  background-color: #2C2827 !important;
}

</style>
