<script lang="ts">
import useConfig from "../../hooks/useConfig";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {onMounted, onUnmounted, ref, stop} from "vue";
import {useNotification} from "naive-ui";
import {PROD} from "@/constant/constant";

export default {
  name: 'BusEnvChooser',
  data: function () {
    // config
    const {theme, changeTheme,} = useConfig()
    const favStore = useFavouriteServiceStore()
    const isFlashing = ref(false);
    let startIntervalId: NodeJS.Timeout | null = null;

    const stopFlashing = () => {
      if (startIntervalId !== null) {
        clearInterval(startIntervalId);
        startIntervalId = null;
        isFlashing.value = false;
      }
    };

    const unsubSelectedEnv = favStore.$onAction(({ name, after }) => {
      if (name === "setSelectedEnv") {
        after(() => {
          console.log("fav store setSelectedEnv updated: stopping to flash");
          stopFlashing()
        });
      }
    });

    const unsubSetSelectedNode = favStore.$onAction(({ name, after }) => {
      if (name === "setSelectedNodeInfo") {
        after(() => {
          if (favStore.selectedNodeInfo.env != '') {
            this.handleSelect(favStore.selectedNodeInfo.env)
            stopFlashing()
          } else {
            favStore.setSelectedEnv(null, notification)
            favStore.setUrl('')
            startIntervalId = setInterval(() => {
              isFlashing.value = !isFlashing.value;
            }, 2000);
          }
        });
      }
    });

    onMounted(() => {
      if (favStore.selectedNodeInfo.env != '') {
        return
      }
      startIntervalId = setInterval(() => {
        isFlashing.value = !isFlashing.value;
      }, 2000);
    });

    onUnmounted(() => {
      unsubSelectedEnv()
      unsubSetSelectedNode()
      stopFlashing()
    });

    const notification= useNotification();

    return {
      theme,
      changeTheme,
      favStore,
      startIntervalId,
      isFlashing,
      notification,
    }
  },
  computed: {
    isProdEnv() {
      return this.favStore.getSelectedEnv != null && this.favStore.getSelectedEnv.key == PROD
    }
  },
  methods: {
    handleSelect(key: string | number) {
      const selectedEnv = this.favStore.getEnv.find((method) => method.key === key)
      if (selectedEnv) {
        this.favStore.setSelectedEnv(selectedEnv, this.notification)
        console.log('handleSelectEnv key', key, 'selectedEnv', selectedEnv)
      }
    },
  },
}

</script>

<template>
  <n-dropdown
      trigger="click"
      :options=favStore.env
      @select=handleSelect>
    <n-button class="button"
              :class="isFlashing ? 'flashing' : isProdEnv ? 'prod' : 'non-prod'"
        round size="large">
      {{favStore.getSelectedEnv == null ? 'ENV' : favStore.getSelectedEnv.label }}
    </n-button>
  </n-dropdown>
</template>

<style>
.button.prod {
  background-color: #FFA24E;
}
.button {
  background-color: #73DC8C;
  transition: background-color 0.7s cubic-bezier(0.42, 0, 0.58, 1), color 0.7s linear;
}
.button.flashing{
  background-color: #231F1F;
  color: #73DC8C
}
</style>