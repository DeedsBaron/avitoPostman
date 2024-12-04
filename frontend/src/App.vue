<script lang="ts">
import {defineComponent} from 'vue'
import {GlobalThemeOverrides, NConfigProvider, NMessageProvider, useNotification} from 'naive-ui'

import {Login} from "./pages";
import useConfig from './hooks/useConfig'
import Postman from "@/pages/Postman.vue";

const themeOverrides: GlobalThemeOverrides = {
  common: {
    borderColor: '#73DC8C',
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
}

export default defineComponent({
  name: 'App',
  components: {Postman, Login, NConfigProvider, NMessageProvider},
  setup() {
    const {theme, changeTheme} = useConfig()
    return {
      theme,
      changeTheme,
      themeOverrides,
    }
  },
})
</script>

<template>
  <n-config-provider class="provider" :theme="theme" :theme-overrides="themeOverrides">
    <n-loading-bar-provider>
      <n-notification-provider>
        <n-message-provider>
          <router-view></router-view>
        </n-message-provider>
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

body {
  font-family: 'Mono', monospace;
  background-color: #1C1818;
  overflow: hidden;
}

.n-input, .n-button, .n-card, .n-config-provider {
  font-family: 'Mono', monospace !important;
}

.provider {
  background-color: #1C1818;
}
</style>
