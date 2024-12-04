<script lang="ts">
import useConfig from "../hooks/useConfig";
import {useEnvStore} from "@/store/env";
import {onMounted, ref, stop} from "vue";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";

export default {
  name: 'EnvChooser',
  data: function () {
    // config
    const {theme, changeTheme,} = useConfig()
    const envStore = useEnvStore()
    const isFlashing = ref(false);
    let startIntervalId: NodeJS.Timeout | null = null;

    const stopFlashing = () => {
      if (startIntervalId !== null) {
        clearInterval(startIntervalId);
        startIntervalId = null;
        isFlashing.value = false;
      }
    };

    envStore.$subscribe(() => {
      stopFlashing();
    });

    onMounted(() => {
      startIntervalId = setInterval(() => {
        isFlashing.value = !isFlashing.value; // Toggle flashing state
      }, 2000);
    });

    return {
      theme,
      changeTheme,
      envStore,
      startIntervalId,
      isFlashing
    }
  },
  methods: {
    handleSelect(key: string | number) {
      console.log(key)
      const selectedEnv = this.envStore.getEnv.find((method) => method.key === key)
      if (selectedEnv) {
        this.envStore.setSelectedMethod(selectedEnv)
      }
    },
  },
}

</script>

<template>
  <n-dropdown
      trigger="click"
      :options=envStore.env
      @select=handleSelect>
    <n-button class="button"
              :class="isFlashing ? 'flashing' : ''"
        round size="large">
      {{envStore.getSelectedEnv == null ? 'ENV' : envStore.getSelectedEnv.label }}
    </n-button>
  </n-dropdown>
</template>

<style>
.button {
  background-color: #73DC8C;
  transition: background-color 0.7s cubic-bezier(0.42, 0, 0.58, 1), color 0.7s linear;
}
.button.flashing{
  background-color: #231F1F;
  color: #80E6C4
}
</style>