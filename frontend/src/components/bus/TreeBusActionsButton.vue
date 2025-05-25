<script lang="ts">
import useConfig from "../../hooks/useConfig";
import {useFavouriteServiceStore} from "@/store/fauvoriteServices";
import {useNotification} from "naive-ui";
import dialogWrap from "@/helpers/dialog_wrap";
import {useFavouriteDatabusStore} from "@/store/fauvoriteDatabus";

export default {
  props: {
    onClick: {
      type: Function,
      required: true,
    },
    topicName: {
      type: String,
      default: '',
    },
    busType: {
      type: String,
      default: '',
    }
  },
  name: 'TreeBusActionsButton',
  setup(props) {
    // config
    const {theme, changeTheme,} = useConfig()
    const favDatabusStore = useFavouriteDatabusStore()
    const showDialog = dialogWrap()
    const notification = useNotification()

    return {
      theme,
      changeTheme,
      favDatabusStore,
      showDialog,
      notification,
      ...props,
    }
  },
  methods: {
    handleClick(e: MouseEvent) {
      e.stopPropagation();
      this.$props.onClick(e)
    },

    handleSelect(key: string | number) {
        if (this.topicName !== '') {
          this.favDatabusStore.handleSelectedBusTopicAction(key as string, this.busType,
              this.topicName, this.showDialog, this.notification)
        }
    },
  },
}

</script>

<template>
  <n-dropdown
      trigger="click"
      :options=favDatabusStore.topicsActionList
      @select=handleSelect>
    <n-button
        text style="font-size: 24px"
        @click="handleClick">
        <slot />
    </n-button>
  </n-dropdown>
</template>

<style>
</style>