<script lang="ts">
import {defineComponent} from 'vue'
import useConfig from "../../hooks/useConfig";

export default defineComponent({
  props: {
      error: {
          type: String,
          default: '',
      },
  },
  name: 'NotificationError',
  setup() {
    const {theme, changeTheme} = useConfig()

    return {
      theme,
      changeTheme,
    }
  },
})
</script>

<template>
  <div class="notification">
    {{ error }}
  </div>
</template>

<style>
.notification {
  max-width: 100%;
  white-space: pre-wrap;
  word-wrap: break-word;
}
</style>